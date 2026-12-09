package dao

import (
	"singlishwords/database"
	"singlishwords/log"
	"singlishwords/model"

	"github.com/jmoiron/sqlx"
)

const (
	sqlDeleteExternalCounts = `DELETE FROM external_response_count;`
	sqlDeleteExternalTotals = `DELETE FROM external_cue_total;`
	sqlInsertExternalCounts = `INSERT INTO external_response_count (cue, response, n)
								VALUES (:cue, :response, :n);`
	sqlInsertExternalTotals = `INSERT INTO external_cue_total (cue, respondents)
								VALUES (:cue, :respondents);`
	sqlGetExternalCounts = `SELECT cue, response, n FROM external_response_count WHERE cue IN (?);`
	sqlGetExternalTotals = `SELECT cue, respondents FROM external_cue_total WHERE cue IN (?);`

	externalInsertBatchSize = 2000
)

type ExternalDAO struct{}

func (o ExternalDAO) ReplaceAll(counts []model.ExternalResponseCount, totals []model.ExternalCueTotal) error {
	db, err := database.GetMySqlDB()
	if db == nil {
		log.Logger.Error("Cannot connect to mysql database.")
		return notConnectedError{}
	}

	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after a successful Commit

	if _, err = tx.Exec(sqlDeleteExternalCounts); err != nil {
		return err
	}
	if _, err = tx.Exec(sqlDeleteExternalTotals); err != nil {
		return err
	}

	for start := 0; start < len(counts); start += externalInsertBatchSize {
		end := start + externalInsertBatchSize
		if end > len(counts) {
			end = len(counts)
		}
		if _, err = tx.NamedExec(sqlInsertExternalCounts, counts[start:end]); err != nil {
			return err
		}
	}
	for start := 0; start < len(totals); start += externalInsertBatchSize {
		end := start + externalInsertBatchSize
		if end > len(totals) {
			end = len(totals)
		}
		if _, err = tx.NamedExec(sqlInsertExternalTotals, totals[start:end]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// cues must already be cleaned (trimmed, lower case).
func (o ExternalDAO) GetByCues(cues []string) ([]model.ExternalResponseCount, []model.ExternalCueTotal, error) {
	if len(cues) == 0 {
		return nil, nil, nil
	}
	db, err := database.GetMySqlDB()
	if db == nil {
		log.Logger.Error("Cannot connect to mysql database.")
		return nil, nil, notConnectedError{}
	}

	var counts []model.ExternalResponseCount
	query, args, err := sqlx.In(sqlGetExternalCounts, cues)
	if err != nil {
		return nil, nil, err
	}
	if err = db.Select(&counts, db.Rebind(query), args...); err != nil {
		return nil, nil, err
	}

	var totals []model.ExternalCueTotal
	query, args, err = sqlx.In(sqlGetExternalTotals, cues)
	if err != nil {
		return nil, nil, err
	}
	if err = db.Select(&totals, db.Rebind(query), args...); err != nil {
		return nil, nil, err
	}
	return counts, totals, nil
}