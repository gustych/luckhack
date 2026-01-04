package glossary

import (
	"sort"
	"strings"
)

// Term represents a glossary entry with dual-audience explanations.
type Term struct {
	Name      string   // Display name
	Plain     string   // "What it means" - no jargon, for newcomers
	Technical string   // "How it works" - full stats, for experts
	Analogy   string   // Real-world comparison to build intuition
	Examples  []string // Example commands or usage
	RelatedTo []string // Other term names
	Category  string   // scoring, economy, gameplay, tokens, security, meta
}

// Glossary holds all known terms keyed by name (lowercase).
var Glossary = map[string]Term{
	"forecastscore": {
		Name:      "ForecastScore",
		Plain:     "How good your prediction was. Higher = you nailed it.",
		Technical: "Log-likelihood score: ln(φ((actual-EV)/SD)) where φ is the normal PDF. Rewards calibrated uncertainty; overconfidence is penalized quadratically.",
		Analogy:   "Like darts: hitting bullseye with confidence scores more than hitting it by luck. Saying 'I'll hit center' and doing it beats 'I'll hit somewhere'.",
		Examples: []string{
			"You predicted 180 ± 10, actual was 182 → Great score!",
			"You predicted 180 ± 5, actual was 190 → Overconfident, penalty.",
		},
		RelatedTo: []string{"GameScore", "EV", "SD"},
		Category:  "scoring",
	},
	"gamescore": {
		Name:      "GameScore",
		Plain:     "Your total performance: prediction skill minus costs minus risks taken.",
		Technical: "GameScore = ForecastScore - λ×Cost - ρ×Risk, where λ and ρ are penalty coefficients. Optimizes for efficiency, not just accuracy.",
		Analogy:   "Like poker: winning hands minus rake minus bad beats from overplaying. Great players win efficiently.",
		Examples: []string{
			"Great prediction (+50) but expensive trades (-20) = GameScore 30",
			"Okay prediction (+30) with low cost (-5) = GameScore 25 (close!)",
		},
		RelatedTo: []string{"ForecastScore", "Cost", "Risk"},
		Category:  "scoring",
	},
	"combinedscore": {
		Name:      "CombinedScore",
		Plain:     "Your leaderboard ranking score. This is what decides who wins.",
		Technical: "Primary sort by CombinedScore, then tie-breakers: ForecastScore → lower Cost → higher MT remaining.",
		Analogy:   "Like Olympic scoring: your main score ranks you, but tie-breakers decide close races.",
		Examples:  []string{"Two teams at 150 points: one with lower cost wins."},
		RelatedTo: []string{"ForecastScore", "GameScore", "TieBreakers"},
		Category:  "scoring",
	},
	"at": {
		Name:      "AT (Action Tokens)",
		Plain:     "Your action budget. Spend these to do things in the game.",
		Technical: "Consumable resource for executing protocol actions. Replenishes each epoch. Not convertible to real value.",
		Analogy:   "Like action points in a board game. Each move costs some. Run out and you can't act.",
		Examples: []string{
			"Submitting a forecast costs 0.1 AT",
			"Large trades cost more AT due to gas simulation",
		},
		RelatedTo: []string{"MT", "Cost"},
		Category:  "tokens",
	},
	"mt": {
		Name:      "MT (Merit Tokens)",
		Plain:     "Your winnings and reputation. Earn these by doing well, spend on perks.",
		Technical: "Non-transferable score tokens. Accumulated from epoch prizes, bounties, and duel wins. Spendable on auctions and AI features.",
		Analogy:   "Like frequent flyer miles. You earn them by performing, spend them on upgrades, but can't cash them out.",
		Examples: []string{
			"Win an epoch → Earn MT based on rank",
			"Spend 50 MT on AI autopilot for an epoch",
		},
		RelatedTo: []string{"AT", "Auction", "Duel"},
		Category:  "tokens",
	},
	"tiebreakers": {
		Name:      "TieBreakers",
		Plain:     "How we decide winners when scores are tied. Be efficient!",
		Technical: "Tie-break order: higher ForecastScore → lower Cost → higher MT remaining. Encourages prediction skill and cost discipline.",
		Analogy:   "Like golf playoffs: if you're tied, who had fewer strokes (cost) on the back nine?",
		Examples:  []string{"Both at 150? The one who spent less on gas wins."},
		RelatedTo: []string{"CombinedScore", "Cost", "MT"},
		Category:  "scoring",
	},
	"cost": {
		Name:      "Cost",
		Plain:     "How much you spent on actions. Lower is better for tie-breakers.",
		Technical: "Aggregate gas and slippage from all executed actions. Included in GameScore penalty and as tie-breaker.",
		Analogy:   "Like shipping fees when shopping. Same product, lower fees = better deal.",
		Examples:  []string{"Small careful trades: low cost. Big splashy moves: high cost."},
		RelatedTo: []string{"GameScore", "Slippage"},
		Category:  "scoring",
	},
	"risk": {
		Name:      "Risk",
		Plain:     "How exposed you are to things going wrong. Balance it wisely.",
		Technical: "Fragility metric based on concentration and leverage. Higher risk increases GameScore penalty coefficient.",
		Analogy:   "Like putting all your eggs in one basket. Might win big, might lose big.",
		Examples:  []string{"All forecasts on one protocol = high risk. Spread out = lower risk."},
		RelatedTo: []string{"GameScore", "ForecastScore"},
		Category:  "gameplay",
	},
	"pool": {
		Name:      "Pool",
		Plain:     "The pot of points available for each protocol. Teams compete for shares of it.",
		Technical: "Fixed points allocation per protocol per epoch. Zero-sum: your gain is someone else's loss.",
		Analogy:   "Like a pizza: fixed size, and everyone's fighting for slices.",
		Examples:  []string{"DriftSwap pool = 12,000 points this epoch. You have 2.8% = 336 points."},
		RelatedTo: []string{"Share", "Protocol"},
		Category:  "gameplay",
	},
	"share": {
		Name:      "Share",
		Plain:     "Your slice of a protocol's point pool. Bigger share = more points.",
		Technical: "Percentage of protocol pool allocated to your team based on relative performance.",
		Analogy:   "Like equity in a company. Own 10%, get 10% of the value.",
		Examples:  []string{"2.8% share of 12,000 pool = 336 points"},
		RelatedTo: []string{"Pool"},
		Category:  "gameplay",
	},
	"epoch": {
		Name:      "Epoch",
		Plain:     "One round of the game. Make predictions, take actions, see results.",
		Technical: "Complete game cycle: FORECAST → ACTION → SETTLE phases with deterministic settlement.",
		Analogy:   "Like an inning in baseball. Everyone gets their turn, then we score.",
		Examples: []string{
			"Epoch 5 just started. You have 10 minutes to forecast.",
			"6 epochs total in this tournament.",
		},
		RelatedTo: []string{"Phase", "Settlement"},
		Category:  "gameplay",
	},
	"phase": {
		Name:      "Phase",
		Plain:     "What part of the round we're in. Forecast, Act, or Settle.",
		Technical: "Timed sub-stages: FORECAST (submit predictions), ACTION (execute trades), SETTLE (resolve outcomes).",
		Analogy:   "Like poker: betting round, then reveal, then showdown.",
		Examples: []string{
			"FORECAST: Submit your predictions",
			"ACTION: Execute your strategy",
			"SETTLE: Watch the results come in",
		},
		RelatedTo: []string{"Epoch"},
		Category:  "gameplay",
	},
	"ev": {
		Name:      "EV (Expected Value)",
		Plain:     "Your best guess for what the number will be.",
		Technical: "Point estimate of the predicted distribution mean. Central tendency of your forecast.",
		Analogy:   "If someone asks 'How many jellybeans in the jar?', your EV is your answer.",
		Examples: []string{
			"Protocol shows 175. You think it'll go up slightly. EV = 180.",
		},
		RelatedTo: []string{"SD", "ForecastScore"},
		Category:  "forecasting",
	},
	"sd": {
		Name:      "SD (Standard Deviation)",
		Plain:     "How sure you are. Low SD = very confident. High SD = hedging your bets.",
		Technical: "Standard deviation of your predictive distribution. Determines score sensitivity to error. ~68% of outcomes within ±1 SD.",
		Analogy:   "Weather forecast: 'Rain tomorrow' (low SD) vs 'Maybe rain this week' (high SD).",
		Examples: []string{
			"SD of 5: You're saying 'I'm 95% sure within ±10'",
			"SD of 50: You're saying 'Could be anywhere in a wide range'",
		},
		RelatedTo: []string{"EV", "ForecastScore", "Confidence"},
		Category:  "forecasting",
	},
	"slippage": {
		Name:      "Slippage",
		Plain:     "The extra cost when your trade moves the market against you.",
		Technical: "Price impact from order size relative to available liquidity depth. Larger orders = more slippage.",
		Analogy:   "Like buying concert tickets: first ones are cheap, last ones cost more as supply drops.",
		Examples: []string{
			"Small trade: 0.1% slippage",
			"Whale trade: 2% slippage",
		},
		RelatedTo: []string{"Cost", "Liquidity"},
		Category:  "trading",
	},
	"payout": {
		Name:      "Payout",
		Plain:     "What you'd win if the tournament ended right now.",
		Technical: "Real-time projection from current rank mapped to prize ladder. Updates after each action.",
		Analogy:   "Like checking your fantasy sports payout mid-game.",
		Examples:  []string{"Rank #3 → Payout: $7,000 (if ended now)"},
		RelatedTo: []string{"Leaderboard", "CombinedScore"},
		Category:  "economy",
	},
	"auction": {
		Name:      "Auction",
		Plain:     "Bid MT to buy special items and advantages.",
		Technical: "Sealed-bid, uniform-price auction. All winners pay the clearing price. Per-team quantity caps apply.",
		Analogy:   "Like a silent auction at a gala. Write your bid, hope you win, pay the going rate.",
		Examples:  []string{"market bid --item OracleQuerySlot --bid 18"},
		RelatedTo: []string{"MT", "Market"},
		Category:  "economy",
	},
	"bounty": {
		Name:      "Bounty",
		Plain:     "Complete a task, earn MT. No judging, automatic verification.",
		Technical: "Deterministic on-chain verification against pre-defined metrics. MT minted from fixed bounty pool.",
		Analogy:   "Like bug bounties in tech: find the thing, prove it, get paid automatically.",
		Examples: []string{
			"Bounty: First to snapshot HopGate state",
			"Bounty: Most efficient score/cost ratio",
		},
		RelatedTo: []string{"MT"},
		Category:  "economy",
	},
	"duel": {
		Name:      "Duel",
		Plain:     "Challenge another team to a mini-match. Winner takes the pot.",
		Technical: "FIFO matchmaking with MT entry fee. Fixed duel pool distribution. Per-team queue caps.",
		Analogy:   "Like poker sit-n-gos: pay to enter, play a quick match, winner takes most.",
		Examples:  []string{"duels queue --entry 10"},
		RelatedTo: []string{"MT"},
		Category:  "gameplay",
	},
	"demo": {
		Name:      "Demo Mode",
		Plain:     "Practice mode with fake opponents. No real money, no pressure.",
		Technical: "Sandbox environment with AI opponents, accelerated epochs (2 min), no payment gate.",
		Analogy:   "Like the tutorial level in a video game. Learn the controls before the real thing.",
		Examples:  []string{"./luckhack-ssh --demo --port 2223"},
		RelatedTo: []string{"Epoch", "Phase"},
		Category:  "meta",
	},
	"market": {
		Name:      "Market",
		Plain:     "The shop where you spend MT on items and tools.",
		Technical: "Command interface for sealed-bid auctions. Items provide in-game advantages.",
		Analogy:   "Like an in-game shop. Spend your earned currency on power-ups.",
		Examples:  []string{"market bid --item HighSignalHint --bid 7"},
		RelatedTo: []string{"Auction", "MT"},
		Category:  "economy",
	},
	"leaderboard": {
		Name:      "Leaderboard",
		Plain:     "The rankings. See where you stand against everyone else.",
		Technical: "Real-time ranking by CombinedScore with tie-breaker resolution. Updates after each action.",
		Analogy:   "Like the scoreboard at a sports event. Your position, your competition, your goal.",
		Examples:  []string{"Press 'l' to see leaderboard"},
		RelatedTo: []string{"CombinedScore", "Payout"},
		Category:  "gameplay",
	},
	"payout_ladder": {
		Name:      "Payout Ladder",
		Plain:     "The prize structure. What each rank wins at the end.",
		Technical: "Fixed rank-to-prize mapping published before event. Top-heavy or flat depending on event.",
		Analogy:   "Like the prize breakdown in a poker tournament. 1st gets X, 2nd gets Y, etc.",
		Examples:  []string{"1st: $15k, 2nd: $10k, 3rd: $7k..."},
		RelatedTo: []string{"Payout", "Leaderboard"},
		Category:  "economy",
	},
	"session": {
		Name:      "Session",
		Plain:     "Your connection to the game. Times out if you're idle too long.",
		Technical: "SSH-authenticated session with 30-minute inactivity timeout. Token-based with fingerprint binding.",
		Analogy:   "Like being logged into a website. Leave too long, you get logged out.",
		Examples:  []string{"Session expires after 30 min idle. Reconnect to continue."},
		RelatedTo: []string{"AuditLog"},
		Category:  "security",
	},
	"wallet_binding": {
		Name:      "Wallet Binding",
		Plain:     "Link your crypto wallet to your team. Needed for prizes.",
		Technical: "EVM address validation with optional signature verification. Required for payout eligibility.",
		Analogy:   "Like adding a bank account for direct deposit. We need to know where to send winnings.",
		Examples:  []string{"wallet bind 0x742d35Cc6634C0532925a3b844Bc9e7595f..."},
		RelatedTo: []string{"Payment"},
		Category:  "security",
	},
	"payment": {
		Name:      "Payment Verification",
		Plain:     "Confirm you've paid the entry fee. Required to play.",
		Technical: "Entry fee verification gate. Manual or on-chain ETH detection (when enabled).",
		Analogy:   "Like the cover charge at a club. Pay at the door, then you're in.",
		Examples:  []string{"payment quote", "payment status"},
		RelatedTo: []string{"Wallet_Binding"},
		Category:  "security",
	},
	"auditlog": {
		Name:      "Audit Log",
		Plain:     "A record of everything you did. Useful for disputes.",
		Technical: "Append-only, hash-chained log of all commands with timestamps and receipts.",
		Analogy:   "Like your bank statement. Every transaction recorded for the record.",
		Examples:  []string{"logs tail", "logs export --format json"},
		RelatedTo: []string{"Session"},
		Category:  "security",
	},
	"glossary": {
		Name:      "Glossary",
		Plain:     "This thing you're reading right now. Look up any term.",
		Technical: "In-game term reference with dual-layer explanations and fuzzy search.",
		Analogy:   "Like the help section, but focused on vocabulary.",
		Examples:  []string{"glossary", "glossary ev", "glossary search token"},
		RelatedTo: []string{"Help"},
		Category:  "meta",
	},
	"protocol": {
		Name:      "Protocol",
		Plain:     "One of the simulated markets you predict and interact with.",
		Technical: "Simulated DeFi protocol with state variables (depth, spread, utilization) that respond to actions.",
		Analogy:   "Like different stocks in a portfolio. Each has its own behavior and risks.",
		Examples: []string{
			"DriftSwap: Simulated DEX with liquidity depth",
			"VaultLend: Simulated lending protocol with utilization rate",
		},
		RelatedTo: []string{"Pool", "Share", "Action"},
		Category:  "gameplay",
	},
	"confidence": {
		Name:      "Confidence",
		Plain:     "How bold or cautious your predictions are. Shown as a visual bar.",
		Technical: "Inverse function of SD. Higher confidence = lower SD = more score sensitivity to error.",
		Analogy:   "Like betting odds. 'Sure thing' bets pay less but are safer. Long shots pay more but rarely hit.",
		Examples: []string{
			"BOLD: Very confident, high risk if wrong",
			"BALANCED: Moderate confidence, reasonable risk",
			"HEDGED: Playing it safe, lower upside",
		},
		RelatedTo: []string{"SD", "Risk"},
		Category:  "forecasting",
	},
	"liquidity": {
		Name:      "Liquidity",
		Plain:     "How easily you can trade without moving the price. More = better.",
		Technical: "Available depth in the order book. Higher liquidity = lower slippage for same-size trades.",
		Analogy:   "Like a busy market vs a quiet shop. Busy markets have more buyers/sellers, less haggling.",
		Examples:  []string{"High liquidity: trade 1000 units with 0.1% slippage."},
		RelatedTo: []string{"Slippage", "Cost"},
		Category:  "trading",
	},
}

// Get returns a term by name (case-insensitive).
func Get(name string) (Term, bool) {
	term, ok := Glossary[strings.ToLower(name)]
	return term, ok
}

// ListCategories returns all unique categories sorted.
func ListCategories() []string {
	seen := make(map[string]bool)
	for _, term := range Glossary {
		seen[term.Category] = true
	}
	categories := make([]string, 0, len(seen))
	for cat := range seen {
		categories = append(categories, cat)
	}
	sort.Strings(categories)
	return categories
}

// ListByCategory returns all terms in a category.
func ListByCategory(category string) []Term {
	var terms []Term
	for _, term := range Glossary {
		if term.Category == category {
			terms = append(terms, term)
		}
	}
	sort.Slice(terms, func(i, j int) bool {
		return terms[i].Name < terms[j].Name
	})
	return terms
}

// Search finds terms matching the query in name, plain, or analogy.
func Search(query string) []Term {
	query = strings.ToLower(query)
	var matches []Term

	for _, term := range Glossary {
		// Check name, plain explanation, and analogy
		if strings.Contains(strings.ToLower(term.Name), query) ||
			strings.Contains(strings.ToLower(term.Plain), query) ||
			strings.Contains(strings.ToLower(term.Analogy), query) {
			matches = append(matches, term)
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Name < matches[j].Name
	})
	return matches
}

// AllTerms returns all terms sorted by name.
func AllTerms() []Term {
	terms := make([]Term, 0, len(Glossary))
	for _, term := range Glossary {
		terms = append(terms, term)
	}
	sort.Slice(terms, func(i, j int) bool {
		return terms[i].Name < terms[j].Name
	})
	return terms
}
