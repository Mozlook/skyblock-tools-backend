package hypixel

type ElectionResponse struct {
	Success     bool      `json:"success"`
	LastUpdated int64     `json:"lastUpdated"`
	Mayor       Mayor     `json:"mayor"`
	Current     *Election `json:"current,omitempty"`
	Cause       string    `json:"cause,omitempty"`
}

type Mayor struct {
	Key      string    `json:"key"`
	Name     string    `json:"name"`
	Perks    []Perk    `json:"perks"`
	Minister *Minister `json:"minister,omitempty"`
	Election *Election `json:"election,omitempty"`
}

type Minister struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Perk Perk   `json:"perk"`
}

type Election struct {
	Year       int         `json:"year"`
	Candidates []Candidate `json:"candidates"`
}

type Candidate struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Perks []Perk `json:"perks"`
	Votes int64  `json:"votes"`
}

type Perk struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Minister    bool   `json:"minister"`
}
