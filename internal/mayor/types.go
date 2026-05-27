package mayor

type Response struct {
	Success bool  `json:"success"`
	Data    State `json:"data"`
	Meta    Meta  `json:"meta"`
}

type Meta struct {
	Source             string `json:"source"`
	FetchedAt          int64  `json:"fetchedAt"`
	HypixelLastUpdated int64  `json:"hypixelLastUpdated"`
}

type State struct {
	Mayor               Person    `json:"mayor"`
	Minister            *Minister `json:"minister,omitempty"`
	ActivePerks         []Perk    `json:"activePerks"`
	ElectedFromElection *Election `json:"electedFromElection,omitempty"`
	CurrentElection     *Election `json:"currentElection,omitempty"`
}

type Person struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Perks []Perk `json:"perks"`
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
