package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"singlishwords/model"
	"singlishwords/utils"
	"strconv"
	"strings"
	"unicode/utf8"
)

func importExternalCounts(file, totalsFile string, perRespondent float64) error {
	if file == "" {
		return fmt.Errorf("-file is required (CSV with columns cue,response,n)")
	}
	if perRespondent <= 0 {
		return fmt.Errorf("-responses-per-respondent must be > 0")
	}

	rows, err := readCSV(file)
	if err != nil {
		return err
	}

	merged := map[[2]string]int{}
	sums := map[string]int{}
	maxN := map[string]int{}
	skipped := 0

	for i, row := range rows {
		if len(row) < 3 {
			skipped++
			continue
		}
		n, convErr := strconv.Atoi(strings.TrimSpace(row[2]))
		if i == 0 && convErr != nil { // header row
			continue
		}
		cue := utils.CleanUpAnswer(row[0])
		resp := utils.CleanUpAnswer(row[1])
		if cue == "" || resp == "" || resp == "?" || convErr != nil || n <= 0 {
			skipped++
			continue
		}
		if utf8.RuneCountInString(cue) > 128 || utf8.RuneCountInString(resp) > 191 {
			fmt.Printf("Skipping over-long value on row %d\n", i+1)
			skipped++
			continue
		}
		key := [2]string{cue, resp}
		merged[key] += n
		sums[cue] += n
		if merged[key] > maxN[cue] {
			maxN[cue] = merged[key]
		}
	}

	given := map[string]int{}
	if totalsFile != "" {
		trows, err := readCSV(totalsFile)
		if err != nil {
			return err
		}
		for _, row := range trows {
			if len(row) < 2 {
				continue
			}
			n, convErr := strconv.Atoi(strings.TrimSpace(row[1]))
			if convErr != nil { // header or bad row
				continue
			}
			given[utils.CleanUpAnswer(row[0])] += n
		}
	}

	counts := make([]model.ExternalResponseCount, 0, len(merged))
	for k, n := range merged {
		counts = append(counts, model.ExternalResponseCount{Cue: k[0], Response: k[1], N: n})
	}

	estimated, clamped := 0, 0
	totals := make([]model.ExternalCueTotal, 0, len(sums))
	for cue, sum := range sums {
		total, ok := given[cue]
		if !ok {
			total = int(math.Ceil(float64(sum) / perRespondent))
			estimated++
		}
		if total < maxN[cue] {
			total = maxN[cue]
			clamped++
		}
		totals = append(totals, model.ExternalCueTotal{Cue: cue, Respondents: total})
	}

	if err := externalDAO.ReplaceAll(counts, totals); err != nil {
		return fmt.Errorf("import failed, nothing changed: %w", err)
	}
	fmt.Printf("Imported %d response rows for %d cues (%d rows skipped)\n", len(counts), len(totals), skipped)
	fmt.Printf("%d cues used the estimate, %d totals raised to their largest count\n", estimated, clamped)
	return nil
	return nil
}

func readCSV(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true

	var rows [][]string
	for {
		row, err := r.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 && len(row) > 0 {
			row[0] = strings.TrimPrefix(row[0], "\ufeff") // Excel BOM
		}
		rows = append(rows, row)
	}
}