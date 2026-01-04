package glossary

// Term represents a glossary entry.
type Term struct {
	Name      string
	Short     string   // 1-line definition
	Long      string   // Full explanation
	Examples  []string // Example commands or usage
	RelatedTo []string // Other term names
	Category  string   // scoring, economy, gameplay, tokens
}

// Glossary holds all known terms keyed by name (lowercase).
var Glossary = map[string]Term{
	"forecastscore": {
		Name:  "ForecastScore",
		Short: "Points from prediction accuracy using proper scoring rules.",
		Long:  "ForecastScore rewards calibrated predictions. High score comes from being right and honest about uncertainty; miscalibration is penalized.",
		Examples: []string{
			"forecast submit --protocol DriftSwap --ev 180 --sd 95",
			"High ForecastScore = accurate predictions with appropriate confidence.",
		},
		RelatedTo: []string{"GameScore", "CombinedScore", "SD"},
		Category:  "scoring",
	},
	"gamescore": {
		Name:  "GameScore",
		Short: "Points - Cost - Risk penalty.",
		Long:  "GameScore = Points - λ*Cost - ρ*Risk. Encourages efficient point collection with low transaction cost and fragility.",
		Examples: []string{"Aim for high points with minimal gas and low fragility."},
		RelatedTo: []string{"ForecastScore", "Cost", "Risk"},
		Category:  "scoring",
	},
	"combinedscore": {
		Name:  "CombinedScore",
		Short: "Leaderboard score using ForecastScore + GameScore tie-breakers.",
		Long:  "CombinedScore decides rank. Tie-breakers: ForecastScore → Cost → MT remaining. MT itself is not score.",
		Examples: []string{"Leaderboard sorted by CombinedScore; MT only breaks ties."},
		RelatedTo: []string{"ForecastScore", "GameScore", "MT"},
		Category:  "scoring",
	},
	"at": {
		Name:  "AT",
		Short: "Access Token: entry chip.",
		Long:  "AT is the access currency for entering episodes. It does not add to score and cannot be redeemed outside the game.",
		Examples: []string{"Spend AT to enter or skip; not part of score."},
		RelatedTo: []string{"MT"},
		Category:  "tokens",
	},
	"mt": {
		Name:  "MT",
		Short: "Merit Token: spendable for tools and tie-breakers.",
		Long:  "MT is a spendable in-game token used for markets, tools, duels, and tie-breakers. MT is not score; remaining MT is a tie-breaker after ForecastScore and Cost.",
		Examples: []string{"market bid --item OracleQuerySlot --bid 18", "duels queue --entry 10"},
		RelatedTo: []string{"AT", "CombinedScore"},
		Category:  "tokens",
	},
	"tiebreakers": {
		Name:  "TieBreakers",
		Short: "ForecastScore → Cost → MT remaining.",
		Long:  "When teams tie on CombinedScore, rank is decided by higher ForecastScore, then lower Cost, then higher MT remaining.",
		Examples: []string{"Cost discipline and MT efficiency matter in ties."},
		RelatedTo: []string{"CombinedScore", "Cost", "MT"},
		Category:  "scoring",
	},
	"cost": {
		Name:  "Cost",
		Short: "Gas/fees spent to act.",
		Long:  "Cost represents gas/fees incurred when acting. Lower cost improves tie-breakers and GameScore.",
		Examples: []string{"act --protocol DriftSwap --action deposit --amount 100"},
		RelatedTo: []string{"GameScore", "CombinedScore"},
		Category:  "scoring",
	},
	"risk": {
		Name:  "Risk",
		Short: "Penalty component for fragility.",
		Long:  "Risk captures exposure and fragility; higher risk reduces GameScore. Strategies should balance EV and risk.",
		Examples: []string{"Diversify forecasts; avoid overexposure to a single protocol."},
		RelatedTo: []string{"GameScore", "ForecastScore"},
		Category:  "gameplay",
	},
	"pool": {
		Name:  "Pool",
		Short: "Fixed points available per protocol per epoch.",
		Long:  "Each protocol has a fixed points pool. Teams compete for share; pool size is known and does not grow during the epoch.",
		Examples: []string{"DriftSwap pool=12,000 points; share=2.8%"},
		RelatedTo: []string{"Share"},
		Category:  "gameplay",
	},
	"share": {
		Name:  "Share",
		Short: "Your percentage of a protocol pool.",
		Long:  "Share is the portion of the protocol’s points pool you currently control. Acting can increase or decrease share.",
		Examples: []string{"share=2.8% on DriftSwap"},
		RelatedTo: []string{"Pool"},
		Category:  "gameplay",
	},
	"epoch": {
		Name:  "Epoch",
		Short: "A full round comprising phases.",
		Long:  "Each epoch includes forecast, action, and settle phases. Pools and leaderboard settle at epoch end.",
		Examples: []string{"epoch 3/6"},
		RelatedTo: []string{"Phase"},
		Category:  "gameplay",
	},
	"phase": {
		Name:  "Phase",
		Short: "Sub-stage inside an epoch.",
		Long:  "Phases include forecast (submit EV/SD), action (execute strategies), and settle (resolve outcomes).",
		Examples: []string{"phase=FORECAST t=12:18"},
		RelatedTo: []string{"Epoch"},
		Category:  "gameplay",
	},
	"payout": {
		Name:  "Payout",
		Short: "If ended now from the prize ladder.",
		Long:  "Displayed payout is what your current rank would earn if the event ended now, based on the published prize ladder.",
		Examples: []string{"payout=$7,000 for rank 3"},
		RelatedTo: []string{"CombinedScore"},
		Category:  "economy",
	},
	"auction": {
		Name:  "Auction",
		Short: "Sealed-bid, uniform-price MT markets.",
		Examples: []string{"market bid --item OracleQuerySlot --bid 18"},
		RelatedTo: []string{"MT", "Cost"},
		Category:  "economy",
		Long:    "Auctions use MT only. Bids are sealed; clearing is uniform-price with per-team caps.",
	},
	"bounty": {
		Name:  "Bounty",
		Short: "Auto-verified tasks mint MT from fixed pools.",
		Long:  "Bounties pay MT when verifiable tasks are completed. No manual judging; rankings are deterministic.",
		Examples: []string{"Discovery(HopGate_snapshot_bucket)", "Efficiency(Δscore/Δcost)"},
		RelatedTo: []string{"MT"},
		Category:  "economy",
	},
	"duel": {
		Name:  "Duel",
		Short: "Matchmade sealed mini-episodes.",
		Long:  "Duels burn MT to enter; rewards come from a fixed duel pool. Caps limit duels per team.",
		Examples: []string{"duels queue --entry 10"},
		RelatedTo: []string{"MT"},
		Category:  "gameplay",
	},
	"demo": {
		Name:  "Demo Mode",
		Short: "Sandbox with AI opponents, fast epochs, no payment requirement.",
		Long:  "Demo mode seeds AI teams, speeds epochs to minutes, and skips payment checks. UI is labeled DEMO MODE.",
		Examples: []string{"./luckhack-ssh --demo --port 2223"},
		RelatedTo: []string{"Phase", "Epoch"},
		Category:  "meta",
	},
}
