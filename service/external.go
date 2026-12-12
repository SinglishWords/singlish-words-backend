package service

import (
	"singlishwords/dao"
	"singlishwords/utils"
)

var externalDAO = dao.ExternalDAO{}

type ExternalCueCounts struct {
	Respondents int            `json:"respondents"`
	Responses   map[string]int `json:"responses"`
}

func GetExternalCounts(cues []string) (map[string]ExternalCueCounts, error) {
	cleaned := make([]string, 0, len(cues))
	seen := make(map[string]struct{}, len(cues))
	for _, cue := range cues {
		key := utils.CleanUpAnswer(cue)
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, key)
	}

	counts, totals, err := externalDAO.GetByCues(cleaned)
	if err != nil {
		return nil, err
	}

	result := make(map[string]ExternalCueCounts, len(totals))
	for _, total := range totals {
		result[total.Cue] = ExternalCueCounts{Respondents: total.Respondents, Responses: map[string]int{}}
	}
	for _, count := range counts {
		entry, exists := result[count.Cue]
		if !exists {
			entry = ExternalCueCounts{Responses: map[string]int{}}
		}
		entry.Responses[count.Response] = count.N
		result[count.Cue] = entry
	}
	return result, nil
}