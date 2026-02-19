package teams

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"sync"
	"time"

	"luckhack-ssh/pkg/storage"

	"github.com/charmbracelet/ssh"
	xssh "golang.org/x/crypto/ssh"
)

var (
	ErrTeamNotFound      = errors.New("team not found")
	ErrTeamAlreadyExists = errors.New("team already exists")
	ErrInvalidEmail      = errors.New("invalid email address")
	ErrKeyAlreadyExists  = errors.New("SSH key already registered")
	ErrEmptyTeamName     = errors.New("team name cannot be empty")
)

// Team represents a registered team with their SSH keys
type Team struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	SSHPublicKeys []string  `json:"ssh_public_keys"`
	LoginToken    string    `json:"login_token,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	Status        string    `json:"status"` // "active", "suspended", "banned"
}

// Registry manages team storage and retrieval
type Registry struct {
	mu       sync.RWMutex
	teams    map[string]*Team  // ID -> Team
	keyIndex map[string]string // SSH key fingerprint -> Team ID
	filepath string
	store    storage.TeamRepository
}

// NewRegistry creates a new team registry with the given file path
func NewRegistry(filepath string) (*Registry, error) {
	r := &Registry{
		teams:    make(map[string]*Team),
		keyIndex: make(map[string]string),
		filepath: filepath,
		store:    nil,
	}

	// If filepath is empty, registry will rely on store only.
	if filepath == "" {
		return r, nil
	}

	// Try to load existing teams
	if err := r.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load teams: %w", err)
	}

	return r, nil
}

// UseStore switches the registry to a storage-backed repository (disables JSON persistence).
func (r *Registry) UseStore(store storage.TeamRepository) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store = store
	r.filepath = ""
}

// Load reads teams from the JSON file
func (r *Registry) Load() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.filepath == "" || r.store != nil {
		return nil
	}

	data, err := os.ReadFile(r.filepath)
	if err != nil {
		return err
	}

	var teams []*Team
	if err := json.Unmarshal(data, &teams); err != nil {
		return fmt.Errorf("failed to unmarshal teams: %w", err)
	}

	// Rebuild maps
	r.teams = make(map[string]*Team)
	r.keyIndex = make(map[string]string)
	updated := false

	for _, team := range teams {
		if team.LoginToken == "" {
			team.LoginToken = generateLoginToken()
			updated = true
		}
		r.teams[team.ID] = team
		for _, key := range team.SSHPublicKeys {
			fingerprint := hashKey(key)
			r.keyIndex[fingerprint] = team.ID
		}
	}

	if updated {
		_ = r.saveUnlocked()
	}

	return nil
}

// Save writes teams to the JSON file
func (r *Registry) Save() error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.filepath == "" || r.store != nil {
		return nil
	}

	teams := make([]*Team, 0, len(r.teams))
	for _, team := range r.teams {
		teams = append(teams, team)
	}

	data, err := json.MarshalIndent(teams, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal teams: %w", err)
	}

	if err := os.WriteFile(r.filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write teams file: %w", err)
	}

	return nil
}

// Register creates a new team with the given details
func (r *Registry) Register(name, email, sshPublicKey string) (*Team, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.store != nil {
		fp := hashKey(sshPublicKey)
		// Validate inputs
		if name == "" {
			return nil, ErrEmptyTeamName
		}
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, ErrInvalidEmail
		}
		id, err := generateID()
		if err != nil {
			return nil, fmt.Errorf("failed to generate team ID: %w", err)
		}
		now := time.Now()
		team := &Team{
			ID:            id,
			Name:          name,
			Email:         email,
			SSHPublicKeys: []string{sshPublicKey},
			LoginToken:    generateLoginToken(),
			CreatedAt:     now,
			Status:        "active",
		}
		if err := r.store.Create(context.Background(), toStorageTeam(team, fp)); err != nil {
			return nil, err
		}
		return team, nil
	}

	// Validate inputs
	if name == "" {
		return nil, ErrEmptyTeamName
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, ErrInvalidEmail
	}

	// Check if key already exists
	keyFingerprint := hashKey(sshPublicKey)
	if _, exists := r.keyIndex[keyFingerprint]; exists {
		return nil, ErrKeyAlreadyExists
	}

	// Generate team ID
	id, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate team ID: %w", err)
	}

	team := &Team{
		ID:            id,
		Name:          name,
		Email:         email,
		SSHPublicKeys: []string{sshPublicKey},
		LoginToken:    generateLoginToken(),
		CreatedAt:     time.Now(),
		Status:        "active",
	}

	r.teams[id] = team
	r.keyIndex[keyFingerprint] = id

	if err := r.saveUnlocked(); err != nil {
		// Rollback
		delete(r.teams, id)
		delete(r.keyIndex, keyFingerprint)
		return nil, err
	}

	return team, nil
}

// GetByID retrieves a team by ID
func (r *Registry) GetByID(id string) (*Team, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	team, exists := r.teams[id]
	if exists {
		return team, nil
	}

	// Fall through to Postgres store for DB-seeded users (e.g. play, alfred.escher)
	if r.store != nil {
		st, err := r.store.GetByID(context.Background(), id)
		if err == nil {
			return fromStorageTeam(st), nil
		}
	}

	return nil, ErrTeamNotFound
}

// GetBySSHKey retrieves a team by SSH public key
func (r *Registry) GetBySSHKey(publicKey ssh.PublicKey) (*Team, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.store != nil {
		fp := hashKey(string(xssh.MarshalAuthorizedKey(publicKey)))
		team, err := r.store.GetBySSHKeyFingerprint(context.Background(), fp)
		if err == nil {
			return fromStorageTeam(team), nil
		}
	}

	// Get the key in authorized_keys format
	keyStr := string(xssh.MarshalAuthorizedKey(publicKey))
	keyFingerprint := hashKey(keyStr)

	teamID, exists := r.keyIndex[keyFingerprint]
	if !exists {
		return nil, ErrTeamNotFound
	}

	team, exists := r.teams[teamID]
	if !exists {
		return nil, ErrTeamNotFound
	}

	return team, nil
}

// AddSSHKey adds a new SSH key to an existing team
func (r *Registry) AddSSHKey(teamID, sshPublicKey string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.store != nil {
		fp := hashKey(sshPublicKey)
		return r.store.AddSSHKey(context.Background(), teamID, sshPublicKey, fp)
	}

	team, exists := r.teams[teamID]
	if !exists {
		return ErrTeamNotFound
	}

	// Check if key already exists
	keyFingerprint := hashKey(sshPublicKey)
	if _, exists := r.keyIndex[keyFingerprint]; exists {
		return ErrKeyAlreadyExists
	}

	team.SSHPublicKeys = append(team.SSHPublicKeys, sshPublicKey)
	r.keyIndex[keyFingerprint] = teamID

	if err := r.saveUnlocked(); err != nil {
		// Rollback
		team.SSHPublicKeys = team.SSHPublicKeys[:len(team.SSHPublicKeys)-1]
		delete(r.keyIndex, keyFingerprint)
		return err
	}

	return nil
}

// Rename updates a team's display name.
func (r *Registry) Rename(teamID, newName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.store != nil {
		return r.store.UpdateName(context.Background(), teamID, newName)
	}

	team, exists := r.teams[teamID]
	if !exists {
		return ErrTeamNotFound
	}
	team.Name = newName
	return r.saveUnlocked()
}

// NameExists checks if a team name is already taken.
func (r *Registry) NameExists(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.store != nil {
		exists, err := r.store.NameExists(context.Background(), name)
		if err != nil {
			return false
		}
		return exists
	}

	for _, t := range r.teams {
		if t.Name == name {
			return true
		}
	}
	return false
}

// ListTeams returns all registered teams
func (r *Registry) ListTeams() []*Team {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.store != nil {
		list, err := r.store.List(context.Background())
		if err != nil {
			return []*Team{}
		}
		var teams []*Team
		for _, t := range list {
			teams = append(teams, fromStorageTeam(t))
		}
		return teams
	}

	teams := make([]*Team, 0, len(r.teams))
	for _, team := range r.teams {
		teams = append(teams, team)
	}

	return teams
}

// saveUnlocked saves without acquiring the lock (caller must hold lock)
func (r *Registry) saveUnlocked() error {
	teams := make([]*Team, 0, len(r.teams))
	for _, team := range r.teams {
		teams = append(teams, team)
	}

	data, err := json.MarshalIndent(teams, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal teams: %w", err)
	}

	if err := os.WriteFile(r.filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write teams file: %w", err)
	}

	return nil
}

// generateID creates a random team ID
func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "team_" + hex.EncodeToString(bytes), nil
}

// hashKey creates a consistent hash/fingerprint of an SSH key
func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", sum[:])
}

// generateLoginToken creates a short-lived login token for first-time access.
func generateLoginToken() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// toStorageTeam converts a domain Team to a storage Team
func toStorageTeam(team *Team, fingerprint string) *storage.Team {
	return &storage.Team{
		ID:            team.ID,
		Name:          team.Name,
		Email:         team.Email,
		SSHPublicKeys: team.SSHPublicKeys,
		LoginToken:    team.LoginToken,
		CreatedAt:     team.CreatedAt,
		Status:        team.Status,
	}
}

// fromStorageTeam converts a storage Team to a domain Team
func fromStorageTeam(team *storage.Team) *Team {
	return &Team{
		ID:            team.ID,
		Name:          team.Name,
		Email:         team.Email,
		SSHPublicKeys: team.SSHPublicKeys,
		LoginToken:    team.LoginToken,
		CreatedAt:     team.CreatedAt,
		Status:        team.Status,
	}
}
