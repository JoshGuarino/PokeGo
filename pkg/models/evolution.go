package models

// Represents a single evolution chain resource
type EvolutionChain struct {
	ID              int           `json:"id"`
	BabyTriggerItem NamedResource `json:"baby_trigger_item"`
	Chain           ChainLink     `json:"chain"`
}

// Represents the chain of evolutions for a single pokemon
type ChainLink struct {
	IsBaby           bool              `json:"is_baby"`
	Species          NamedResource     `json:"species"`
	EvolutionDetails []EvolutionDetail `json:"evolution_details"`
	EvolvesTo        []ChainLink       `json:"evolves_to"`
}

// Represents the details of an evolution
type EvolutionDetail struct {
	VersionGroup          NamedResource                 `json:"version_group"`
	IsDefault             bool                          `json:"is_default"`
	Item                  NamedResource                 `json:"item"`
	Trigger               NamedResource                 `json:"trigger"`
	Gender                int                           `json:"gender"`
	HeldItem              NamedResource                 `json:"held_item"`
	KnownMove             NamedResource                 `json:"known_move"`
	KnownMoveType         NamedResource                 `json:"known_move_type"`
	Location              NamedResource                 `json:"location"`
	MinLevel              int                           `json:"min_level"`
	MinHappiness          int                           `json:"min_happiness"`
	MinBeauty             int                           `json:"min_beauty"`
	MinAffection          int                           `json:"min_affection"`
	NearSpecialRock       bool                          `json:"near_special_rock"`
	NeedsMultiplayer      bool                          `json:"needs_multiplayer"`
	NeedsOverworldRain    bool                          `json:"needs_overworld_rain"`
	PartySpecies          NamedResource                 `json:"party_species"`
	PartyType             NamedResource                 `json:"party_type"`
	RelativePhysicalStats int                           `json:"relative_physical_stats"`
	TimeOfDay             string                        `json:"time_of_day"`
	TradeSpecies          NamedResource                 `json:"trade_species"`
	TurnUpsideDown        bool                          `json:"turn_upside_down"`
	Region                NamedResource                 `json:"region"`
	RequiredPokemonForm   NamedResource                 `json:"required_pokemon_form"`
	EvolvedPokemonForm    NamedResource                 `json:"evolved_pokemon_form"`
	UsedMove              NamedResource                 `json:"used_move"`
	MinMoveCount          int                           `json:"min_move_count"`
	MinSteps              int                           `json:"min_steps"`
	MinDamageTaken        int                           `json:"min_damage_taken"`
	AllowedNatures        []NamedResource               `json:"allowed_natures"`
	ConditionExpression   *EvolutionConditionExpression `json:"condition_expression"`
}

// Represents an additional evolution condition expressed in reverse Polish notation
type EvolutionConditionExpression struct {
	Expression       string          `json:"expression"`
	PercentageChance int             `json:"percentage_chance"`
	Variables        []NamedResource `json:"variables"`
}

// Represents a single evolution trigger resource
type EvolutionTrigger struct {
	ID             int             `json:"id"`
	Name           string          `json:"name"`
	Names          []Name          `json:"names"`
	PokemonSpecies []NamedResource `json:"pokemon_species"`
}

// Represents a single evolution variable resource
type EvolutionVariable struct {
	ID           int           `json:"id"`
	Name         string        `json:"name"`
	Symbol       string        `json:"symbol"`
	DataType     string        `json:"data_type"`
	Source       string        `json:"source"`
	VersionGroup NamedResource `json:"version_group"`
	Names        []Name        `json:"names"`
	Descriptions []Description `json:"descriptions"`
}
