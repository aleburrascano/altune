`downloadfrommonitoring` serves download's pipeline event port from `monitoring`, the only writer of `client_events`.

## Must not

- Add a field or a name of its own: the event name, its fields and its event id come whole from download, and `monitoring` refuses any name the catalog does not list as sent by the server.
