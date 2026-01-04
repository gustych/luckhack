package wallets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"luckhack-ssh/pkg/storage"

	"github.com/charmbracelet/log"
)

var (
	ErrWalletNotFound       = errors.New("wallet not found")
	ErrWalletAlreadyBound   = errors.New("wallet already bound to this team")
	ErrWalletInUse          = errors.New("wallet address already bound to another team")
	ErrInvalidWalletAddress = errors.New("invalid wallet address format")
	ErrTeamNotFound         = errors.New("team not found")
	ErrNotAuthorized        = errors.New("not authorized to perform this action")
)

// PaymentStatus represents the payment verification state
type PaymentStatus string

const (
	PaymentUnpaid   PaymentStatus = "unpaid"
	PaymentPending  PaymentStatus = "pending"
	PaymentVerified PaymentStatus = "verified"
)

// PaymentMethod represents the payment method used
type PaymentMethod string

const (
	PaymentCrypto PaymentMethod = "crypto"
	PaymentManual PaymentMethod = "manual"
)

// WalletBinding represents a team's wallet address and payment status
type WalletBinding struct {
	TeamID            string        `json:"team_id"`
	TeamName          string        `json:"team_name"`
	WalletAddress     string        `json:"wallet_address"`
	PaymentStatus     PaymentStatus `json:"payment_status"`
	PaymentReference  string        `json:"payment_reference,omitempty"`
	PaymentMethod     PaymentMethod `json:"payment_method,omitempty"`
	BoundAt           time.Time     `json:"bound_at"`
	PaymentVerifiedAt *time.Time    `json:"payment_verified_at,omitempty"`
	VerifiedBy        string        `json:"verified_by,omitempty"` // admin or system
	LastCheckedAt     *time.Time    `json:"last_checked_at,omitempty"`
}

// WalletOperation represents an audit log entry for wallet operations
type WalletOperation struct {
	ID            string    `json:"id"`
	TeamID        string    `json:"team_id"`
	Operation     string    `json:"operation"` // "bind", "verify", "check", "unbind"
	WalletAddress string    `json:"wallet_address,omitempty"`
	Status        string    `json:"status"` // "success", "failed"
	Message       string    `json:"message"`
	Timestamp     time.Time `json:"timestamp"`
	IPAddress     string    `json:"ip_address,omitempty"`
}

// Registry manages wallet bindings and payment verification
type Registry struct {
	mu              sync.RWMutex
	bindings        map[string]*WalletBinding // team ID -> WalletBinding
	addressIndex    map[string]string         // wallet address -> team ID
	operations      []*WalletOperation        // audit log
	filepath        string
	operationsLimit int // max operations to keep in memory
	store           storage.WalletRepository
}

// NewRegistry creates a new wallet registry
func NewRegistry(filepath string) (*Registry, error) {
	r := &Registry{
		bindings:        make(map[string]*WalletBinding),
		addressIndex:    make(map[string]string),
		operations:      make([]*WalletOperation, 0),
		filepath:        filepath,
		operationsLimit: 1000, // keep last 1000 operations
		store:           nil,
	}

	// Try to load existing bindings
	if filepath != "" {
		if err := r.Load(); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load wallet bindings: %w", err)
		}
	}

	return r, nil
}

// UseStore switches to a storage-backed repo (disables JSON persistence).
func (r *Registry) UseStore(store storage.WalletRepository) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store = store
	r.filepath = ""
}

// ValidateEVMAddress validates an Ethereum-compatible wallet address
func ValidateEVMAddress(address string) error {
	// EVM addresses are 42 characters: 0x + 40 hex characters
	if len(address) != 42 {
		return fmt.Errorf("%w: address must be 42 characters (0x + 40 hex)", ErrInvalidWalletAddress)
	}

	if !strings.HasPrefix(address, "0x") {
		return fmt.Errorf("%w: address must start with 0x", ErrInvalidWalletAddress)
	}

	// Check if the rest is valid hex
	hexPart := address[2:]
	matched, err := regexp.MatchString("^[0-9a-fA-F]{40}$", hexPart)
	if err != nil || !matched {
		return fmt.Errorf("%w: address must contain only hexadecimal characters", ErrInvalidWalletAddress)
	}

	return nil
}

// BindWallet binds a wallet address to a team
func (r *Registry) BindWallet(teamID, teamName, walletAddress string) (*WalletBinding, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Validate the wallet address
	if err := ValidateEVMAddress(walletAddress); err != nil {
		r.logOperation(teamID, "bind", walletAddress, "failed", err.Error(), "")
		return nil, err
	}

	// Normalize address to lowercase for consistency
	walletAddress = strings.ToLower(walletAddress)

	if r.store != nil {
		ctx := context.Background()

		if existing, err := r.store.GetByWallet(ctx, walletAddress); err == nil && existing.TeamID != teamID {
			r.logOperation(teamID, "bind", walletAddress, "failed", "wallet already bound to another team", "")
			return nil, ErrWalletInUse
		} else if err != nil && !errors.Is(err, storage.ErrNotFound) {
			return nil, err
		}

		if existing, err := r.store.GetByTeamID(ctx, teamID); err == nil {
			if strings.EqualFold(existing.Wallet, walletAddress) {
				return nil, ErrWalletAlreadyBound
			}
		} else if !errors.Is(err, storage.ErrNotFound) {
			return nil, err
		}

		binding := &WalletBinding{
			TeamID:        teamID,
			TeamName:      teamName,
			WalletAddress: walletAddress,
			PaymentStatus: PaymentUnpaid,
			BoundAt:       time.Now(),
		}

		if err := r.store.Bind(ctx, toStorageBinding(binding)); err != nil {
			return nil, err
		}

		r.logOperation(teamID, "bind", walletAddress, "success", "wallet bound successfully", "")
		log.Info("Wallet bound",
			"team_id", teamID,
			"team_name", teamName,
			"wallet", walletAddress,
		)
		return binding, nil
	}

	// Check if team already has a wallet bound
	if existing, exists := r.bindings[teamID]; exists {
		if existing.WalletAddress == walletAddress {
			return nil, ErrWalletAlreadyBound
		}
		// Allow rebinding: remove old address from index
		delete(r.addressIndex, existing.WalletAddress)
	}

	// Check if wallet is already bound to another team
	if existingTeamID, exists := r.addressIndex[walletAddress]; exists && existingTeamID != teamID {
		r.logOperation(teamID, "bind", walletAddress, "failed", "wallet already bound to another team", "")
		return nil, ErrWalletInUse
	}

	// Create binding
	binding := &WalletBinding{
		TeamID:        teamID,
		TeamName:      teamName,
		WalletAddress: walletAddress,
		PaymentStatus: PaymentUnpaid,
		BoundAt:       time.Now(),
	}

	r.bindings[teamID] = binding
	r.addressIndex[walletAddress] = teamID

	// Log operation
	r.logOperation(teamID, "bind", walletAddress, "success", "wallet bound successfully", "")

	if err := r.saveUnlocked(); err != nil {
		// Rollback
		delete(r.bindings, teamID)
		delete(r.addressIndex, walletAddress)
		return nil, err
	}

	log.Info("Wallet bound",
		"team_id", teamID,
		"team_name", teamName,
		"wallet", walletAddress,
	)

	return binding, nil
}

// GetBinding retrieves a wallet binding for a team
func (r *Registry) GetBinding(teamID string) (*WalletBinding, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.store != nil {
		binding, err := r.store.GetByTeamID(context.Background(), teamID)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return nil, ErrWalletNotFound
			}
			return nil, err
		}
		return fromStorageBinding(binding), nil
	}

	binding, exists := r.bindings[teamID]
	if !exists {
		return nil, ErrWalletNotFound
	}

	return binding, nil
}

// GetByAddress retrieves a wallet binding by address
func (r *Registry) GetByAddress(address string) (*WalletBinding, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	address = strings.ToLower(address)

	if r.store != nil {
		binding, err := r.store.GetByWallet(context.Background(), address)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return nil, ErrWalletNotFound
			}
			return nil, err
		}
		return fromStorageBinding(binding), nil
	}

	teamID, exists := r.addressIndex[address]
	if !exists {
		return nil, ErrWalletNotFound
	}

	binding, exists := r.bindings[teamID]
	if !exists {
		return nil, ErrWalletNotFound
	}

	return binding, nil
}

// VerifyPayment marks a team's payment as verified
func (r *Registry) VerifyPayment(teamID, verifiedBy string, method PaymentMethod) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.store != nil {
		ctx := context.Background()
		binding, err := r.store.GetByTeamID(ctx, teamID)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		now := time.Now()
		if err := r.store.Verify(ctx, teamID, verifiedBy); err != nil {
			return err
		}

		r.logOperation(teamID, "verify", binding.Wallet, "success",
			fmt.Sprintf("payment verified by %s via %s", verifiedBy, method), "")

		log.Info("Payment verified",
			"team_id", teamID,
			"wallet", binding.Wallet,
			"verified_by", verifiedBy,
			"method", method,
		)

		// Keep in-memory mirror updated for callers that rely on it.
		r.bindings[teamID] = &WalletBinding{
			TeamID:            teamID,
			TeamName:          "",
			WalletAddress:     binding.Wallet,
			PaymentStatus:     PaymentVerified,
			PaymentMethod:     method,
			PaymentVerifiedAt: &now,
			VerifiedBy:        verifiedBy,
		}
		return nil
	}

	binding, exists := r.bindings[teamID]
	if !exists {
		return ErrWalletNotFound
	}

	now := time.Now()
	binding.PaymentStatus = PaymentVerified
	binding.PaymentMethod = method
	binding.PaymentVerifiedAt = &now
	binding.VerifiedBy = verifiedBy

	r.logOperation(teamID, "verify", binding.WalletAddress, "success",
		fmt.Sprintf("payment verified by %s via %s", verifiedBy, method), "")

	if err := r.saveUnlocked(); err != nil {
		return err
	}

	log.Info("Payment verified",
		"team_id", teamID,
		"wallet", binding.WalletAddress,
		"verified_by", verifiedBy,
		"method", method,
	)

	return nil
}

// CheckPaymentStatus checks and updates the last checked timestamp
func (r *Registry) CheckPaymentStatus(teamID string) (PaymentStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.store != nil {
		binding, err := r.store.GetByTeamID(context.Background(), teamID)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return PaymentUnpaid, ErrWalletNotFound
			}
			return PaymentUnpaid, err
		}

		r.logOperation(teamID, "check", binding.Wallet, "success",
			fmt.Sprintf("payment status: %s", binding.Status), "")

		return PaymentStatus(binding.Status), nil
	}

	binding, exists := r.bindings[teamID]
	if !exists {
		return PaymentUnpaid, ErrWalletNotFound
	}

	now := time.Now()
	binding.LastCheckedAt = &now

	r.logOperation(teamID, "check", binding.WalletAddress, "success",
		fmt.Sprintf("payment status: %s", binding.PaymentStatus), "")

	r.saveUnlocked()

	return binding.PaymentStatus, nil
}

// MarkPaymentPending marks a team's payment as pending (e.g., after quote issuance).
func (r *Registry) MarkPaymentPending(teamID string, method PaymentMethod, ref string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.store != nil {
		ctx := context.Background()
		if err := r.store.MarkPending(ctx, teamID, string(method), ref); err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		r.logOperation(teamID, "payment_pending", "", "success", "payment quote issued", "")
		return nil
	}

	binding, exists := r.bindings[teamID]
	if !exists {
		return ErrWalletNotFound
	}

	binding.PaymentStatus = PaymentPending
	binding.PaymentMethod = method
	binding.PaymentReference = ref
	now := time.Now()
	binding.LastCheckedAt = &now

	r.logOperation(teamID, "payment_pending", binding.WalletAddress, "success", "payment quote issued", "")

	return r.saveUnlocked()
}

// IsPaymentVerified checks if a team has verified payment
func (r *Registry) IsPaymentVerified(teamID string) bool {
	r.mu.RLock()
	store := r.store
	r.mu.RUnlock()

	if store != nil {
		binding, err := store.GetByTeamID(context.Background(), teamID)
		if err != nil {
			return false
		}
		return binding.Status == string(PaymentVerified)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	binding, exists := r.bindings[teamID]
	if !exists {
		return false
	}

	return binding.PaymentStatus == PaymentVerified
}

// ListPendingPayments returns all teams with unpaid or pending status
func (r *Registry) ListPendingPayments() []*WalletBinding {
	if r.store != nil {
		list, err := r.store.ListPending(context.Background())
		if err != nil {
			return []*WalletBinding{}
		}
		bindings := make([]*WalletBinding, 0, len(list))
		for _, b := range list {
			bindings = append(bindings, fromStorageBinding(b))
		}
		return bindings
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var pending []*WalletBinding
	for _, binding := range r.bindings {
		if binding.PaymentStatus == PaymentUnpaid || binding.PaymentStatus == PaymentPending {
			pending = append(pending, binding)
		}
	}

	return pending
}

// ListAllBindings returns all wallet bindings
func (r *Registry) ListAllBindings() []*WalletBinding {
	if r.store != nil {
		list, err := r.store.ListAll(context.Background())
		if err != nil {
			return []*WalletBinding{}
		}
		bindings := make([]*WalletBinding, 0, len(list))
		for _, b := range list {
			bindings = append(bindings, fromStorageBinding(b))
		}
		return bindings
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	bindings := make([]*WalletBinding, 0, len(r.bindings))
	for _, binding := range r.bindings {
		bindings = append(bindings, binding)
	}

	return bindings
}

// GetOperations returns recent wallet operations for a team
func (r *Registry) GetOperations(teamID string, limit int) []*WalletOperation {
	if r.store != nil {
		ops, err := r.store.GetOperations(context.Background(), teamID, limit)
		if err != nil {
			return []*WalletOperation{}
		}
		converted := make([]*WalletOperation, 0, len(ops))
		for _, op := range ops {
			converted = append(converted, fromStorageOperation(op))
		}
		return converted
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var ops []*WalletOperation
	count := 0

	// Iterate from newest to oldest
	for i := len(r.operations) - 1; i >= 0 && count < limit; i-- {
		if r.operations[i].TeamID == teamID {
			ops = append(ops, r.operations[i])
			count++
		}
	}

	return ops
}

// logOperation adds an operation to the audit log (must be called with lock held)
func (r *Registry) logOperation(teamID, operation, walletAddress, status, message, ipAddress string) {
	op := &WalletOperation{
		ID:            fmt.Sprintf("op_%d", time.Now().UnixNano()),
		TeamID:        teamID,
		Operation:     operation,
		WalletAddress: walletAddress,
		Status:        status,
		Message:       message,
		Timestamp:     time.Now(),
		IPAddress:     ipAddress,
	}

	if r.store != nil {
		_ = r.store.LogOperation(context.Background(), toStorageOperation(op))
		return
	}

	r.operations = append(r.operations, op)

	// Trim operations if exceeding limit
	if len(r.operations) > r.operationsLimit {
		r.operations = r.operations[len(r.operations)-r.operationsLimit:]
	}
}

// Load reads wallet bindings from the JSON file
func (r *Registry) Load() error {
	if r.filepath == "" || r.store != nil {
		return nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := os.ReadFile(r.filepath)
	if err != nil {
		return err
	}

	var stored struct {
		Bindings   []*WalletBinding   `json:"bindings"`
		Operations []*WalletOperation `json:"operations"`
	}

	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("failed to unmarshal wallet data: %w", err)
	}

	// Rebuild maps
	r.bindings = make(map[string]*WalletBinding)
	r.addressIndex = make(map[string]string)

	for _, binding := range stored.Bindings {
		r.bindings[binding.TeamID] = binding
		r.addressIndex[binding.WalletAddress] = binding.TeamID
	}

	r.operations = stored.Operations
	if r.operations == nil {
		r.operations = make([]*WalletOperation, 0)
	}

	log.Info("Wallet bindings loaded",
		"bindings", len(r.bindings),
		"operations", len(r.operations),
		"file", r.filepath,
	)

	return nil
}

// Save writes wallet bindings to the JSON file
func (r *Registry) Save() error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.saveUnlocked()
}

// saveUnlocked saves without acquiring the lock (caller must hold lock)
func (r *Registry) saveUnlocked() error {
	if r.store != nil || r.filepath == "" {
		return nil
	}

	bindings := make([]*WalletBinding, 0, len(r.bindings))
	for _, binding := range r.bindings {
		bindings = append(bindings, binding)
	}

	stored := struct {
		Bindings   []*WalletBinding   `json:"bindings"`
		Operations []*WalletOperation `json:"operations"`
	}{
		Bindings:   bindings,
		Operations: r.operations,
	}

	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal wallet data: %w", err)
	}

	if err := os.WriteFile(r.filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write wallet bindings file: %w", err)
	}

	return nil
}

// toStorageBinding converts a domain binding to a storage binding.
func toStorageBinding(b *WalletBinding) *storage.WalletBinding {
	return &storage.WalletBinding{
		TeamID:     b.TeamID,
		Wallet:     strings.ToLower(b.WalletAddress),
		Status:     string(b.PaymentStatus),
		Method:     string(b.PaymentMethod),
		Reference:  b.PaymentReference,
		BoundAt:    b.BoundAt,
		VerifiedAt: b.PaymentVerifiedAt,
		VerifiedBy: b.VerifiedBy,
	}
}

// fromStorageBinding converts a storage binding to a domain binding.
func fromStorageBinding(b *storage.WalletBinding) *WalletBinding {
	status := PaymentStatus(b.Status)
	if status == "" {
		status = PaymentUnpaid
	}
	return &WalletBinding{
		TeamID:            b.TeamID,
		TeamName:          "",
		WalletAddress:     strings.ToLower(b.Wallet),
		PaymentStatus:     status,
		PaymentReference:  b.Reference,
		PaymentMethod:     PaymentMethod(b.Method),
		BoundAt:           b.BoundAt,
		PaymentVerifiedAt: b.VerifiedAt,
		VerifiedBy:        b.VerifiedBy,
	}
}

// toStorageOperation converts an audit log entry to storage.
func toStorageOperation(op *WalletOperation) *storage.WalletOperation {
	return &storage.WalletOperation{
		ID:            op.ID,
		TeamID:        op.TeamID,
		Operation:     op.Operation,
		WalletAddress: op.WalletAddress,
		Status:        op.Status,
		Message:       op.Message,
		IPAddress:     op.IPAddress,
		CreatedAt:     op.Timestamp,
	}
}

// fromStorageOperation converts a storage audit entry to the domain type.
func fromStorageOperation(op *storage.WalletOperation) *WalletOperation {
	return &WalletOperation{
		ID:            op.ID,
		TeamID:        op.TeamID,
		Operation:     op.Operation,
		WalletAddress: op.WalletAddress,
		Status:        op.Status,
		Message:       op.Message,
		IPAddress:     op.IPAddress,
		Timestamp:     op.CreatedAt,
	}
}
