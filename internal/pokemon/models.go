package pokemon

type Encounter struct {
	Pokemon  Pokemon
	Location Location
}

type PokemonEncounters struct {
    Pokemon    Pokemon
    Encounters []Location
}

type Pokemon struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	ExpType     int    `json:"exp_type"`
	ExpTypeName string `json:"exp_type_name"`
	CatchRate   int    `json:"catch_rate"`
	Obtainable  bool   `json:"obtainable"`
	GenderRatio int    `json:"gender_ratio"`
	Height      int    `json:"height"`
	Weight      int    `json:"weight"`

	EggGroups  []string    `json:"egg_groups"`
	Abilities  []Ability   `json:"abilities"`
	Forms      []Form      `json:"forms"`
	Evolutions []Evolution `json:"evolutions"`
	Moves      []Move      `json:"moves"`
	Types      []string    `json:"types"`

	Stats     Stats      `json:"stats"`
	Yields    Yields     `json:"yields"`
	Tiers     []string   `json:"tiers"`
	HeldItems []HeldItem `json:"held_items"`
	Locations []Location `json:"locations"`
}

type Ability struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Form struct {
	FormID     int    `json:"form_id"`
	ID         int    `json:"id"`
	Name       string `json:"name"`
	IsCostume  bool   `json:"is_costume"`
	IsReleased bool   `json:"is_released"`
}

type Evolution struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Value    int    `json:"val"`
	ItemName string `json:"item_name"`
}

type Move struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Level int    `json:"level"`
}

type Stats struct {
	HP        int `json:"hp"`
	Attack    int `json:"attack"`
	Defense   int `json:"defense"`
	Speed     int `json:"speed"`
	SpAttack  int `json:"sp_attack"`
	SpDefense int `json:"sp_defense"`
}

type Yields struct {
	Exp         int `json:"exp"`
	EVHP        int `json:"ev_hp"`
	EVAttack    int `json:"ev_attack"`
	EVDefense   int `json:"ev_defense"`
	EVSpeed     int `json:"ev_speed"`
	EVSpAttack  int `json:"ev_sp_attack"`
	EVSpDefense int `json:"ev_sp_defense"`
}

type HeldItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Location struct {
	Form             int    `json:"form"`
	Type             string `json:"type"`
	RegionID         int    `json:"region_id"`
	RegionName       string `json:"region_name"`
	LocationID       int    `json:"location_id"`
	LocationName     string `json:"location_name"`
	LocationNameFull string `json:"location_name_full"`
	MinLevel         int    `json:"min_level"`
	MaxLevel         int    `json:"max_level"`
	Season           string `json:"season"`
	IsHorde3x        bool   `json:"is_horde_3x"`
	IsHorde5x        bool   `json:"is_horde_5x"`
	RarityFlags      int    `json:"rarity_flags"`
	RarityMorning    string `json:"rarity_morning"`
	RarityDay        string `json:"rarity_day"`
	RarityNight      string `json:"rarity_night"`
}
