`lintarch` holds go-api's table writes to Rule 6 of `apps/api/README.md`: only the module that owns a table writes it.

It hides how ownership is read from the code, which changes when the layout or the SQL does: the tables are what `migrations/*.sql` leave after every create, drop and rename; a write is an `INSERT INTO`, `UPDATE`, `DELETE FROM`, `MERGE INTO` or `TRUNCATE` in a Go string of a module or `cmd`; the owner is the one module whose `internal/adapters/persistence/*_repo.go` writes the table. `retiring.txt` lists the tables kept with no writer for a switch back, each with the ticket that stopped its writes.

`apps/api/checks/table-owners.sh` runs it on every push, and `apps/api/scripts/featurefacts` reads its `--tables` lines, a table, a space and its owner.

## Must not
- Count SQL built at run time, such as a table name in `fmt.Sprintf`: it reads the text of the code, so such a write is not seen, and a module that builds one answers for it in review.
- Pass a folder with no migration: a wrong folder would read as clean, so it exits 2 instead.
- Change the `--tables` line without `featurefacts`: it splits each line at the first space.
