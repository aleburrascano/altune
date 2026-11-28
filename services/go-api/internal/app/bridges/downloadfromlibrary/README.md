`downloadfromlibrary` serves download's ports from `library`.

## Must not

- Know download's upgrade state: `download.New` joins its own `acquisition_upgrade_state` to the library half of the track ledger, so a library write never touches it.
