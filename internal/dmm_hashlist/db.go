package dmm_hashlist

import (
	"fmt"

	"github.com/MunifTanjim/stremthru/internal/db"
)

type DMMHashlist struct {
	Id         string       `json:"id"`
	EntryCount int          `json:"entry_count"`
	CAt        db.Timestamp `json:"cat"`
}

type ColumnStruct struct {
	Id         string
	EntryCount string
	CAt        string
}

const TableName = "dmm_hashlist"

var Column = ColumnStruct{
	Id:         "id",
	EntryCount: "entry_count",
	CAt:        "cat",
}

var list_ids_query = fmt.Sprintf(
	"SELECT %s FROM %s",
	Column.Id,
	TableName,
)

// ListIds returns the ids of the processed hashlists.
func ListIds() (map[string]struct{}, error) {
	rows, err := db.Query(list_ids_query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := map[string]struct{}{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

var insert_query = fmt.Sprintf(
	"INSERT INTO %s (%s, %s) VALUES (?, ?)",
	TableName,
	Column.Id,
	Column.EntryCount,
)

func Insert(id string, entryCount int) error {
	_, err := db.Exec(insert_query, id, entryCount)
	return err
}

var delete_all_query = fmt.Sprintf("DELETE FROM %s", TableName)

func DeleteAll() error {
	_, err := db.Exec(delete_all_query)
	return err
}
