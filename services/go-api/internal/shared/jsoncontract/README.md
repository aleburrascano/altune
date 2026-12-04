Contracts: `jsoncontract` owns how a JSON contract fixture is compared with a live response and updated.

## Must not

- Let a test binary that imports it declare `-update-contract`: this package registers that flag.
- Write a wire fixture by hand: the real handler writes it with `services/go-api/scripts/update-wire-contracts.sh`, so the client decodes what the server sends.
