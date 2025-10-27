package helper

import "database/sql"

func CommitRollback(tx *sql.Tx) {
	err := recover()
	if err != nil {
		errorRollback := tx.Rollback()
		PanicError(errorRollback)
		panic(err)
	}
	errorCommit := tx.Commit()
	PanicError(errorCommit)
}
