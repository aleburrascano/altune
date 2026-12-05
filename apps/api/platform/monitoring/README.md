`monitoring` shows operators the backend's health, metrics and alerts.

## Must not

- Read another module directly: every reading comes through a port in `ports/ports.go` that a `monitoringfrom<module>` bridge serves, so the alert rules and metric definitions stay here and a source can change without touching them.
