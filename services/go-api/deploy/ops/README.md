Tools an operator runs by hand on the VM, outside a release: the app database role, the cookie jar folder, snapshot restore and DuckDNS records.

## Must not

- Be called by a release, rollback or smoke script. A release has to pass on a VM where nobody ran a tool from here, and a tool here changes live state a release never expects.
- Gain a tool the deploy skill does not name. An operator finds a tool through the skill, so an unnamed one is never run and rots.
