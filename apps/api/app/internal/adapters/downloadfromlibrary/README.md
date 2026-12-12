`downloadfromlibrary` serves download's ports from `library`.

## Must not

- Know download's upgrade state: `download.New` joins its own `download_upgrade_state` to the library half of the track ledger, so a library write never touches it.
- Complete a track without running `Completion.Events` through `download`'s outbox inside the same track write: the events and the completion commit or roll back together.
