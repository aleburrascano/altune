`downloadfromlibrary` serves download's ports from `library`.

## Must not

- Know download's upgrade state or acquisition evidence: `download.New` joins its own `download_upgrade_state` and `download_acquisition_evidence` to the library half of the track ledger, so a library write never touches them.
- Complete a track without running `Completion.Events` through `download`'s outbox inside the same track write: the events and the completion commit or roll back together.
