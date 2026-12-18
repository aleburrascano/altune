`egress` builds the clients, transports and request helpers that every outbound call goes through.

## Must not

- Let the guarded or live transport dial an address that is not public: a provider's redirect could otherwise reach the cloud metadata service or a private host.
- Read a response past its cap: a capped client fails a body announced or streamed past its limit, and the helpers read one byte past their limit and then fail with `ErrBodyTooLarge` (only `GetBytesPrefix` keeps the start), so one huge answer cannot fill memory or pass as whole.
