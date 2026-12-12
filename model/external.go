package model

type ExternalResponseCount struct {
	Cue      string `json:"cue" db:"cue"`
	Response string `json:"response" db:"response"`
	N        int    `json:"n" db:"n"`
}

type ExternalCueTotal struct {
	Cue         string `json:"cue" db:"cue"`
	Respondents int    `json:"respondents" db:"respondents"`
}