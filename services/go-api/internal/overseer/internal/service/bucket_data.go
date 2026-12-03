package service

const PanelUnavailable = "panel unavailable"

type UnavailableData struct{}

func (UnavailableData) IsBucketData() {}

func (BackendPerfData) IsBucketData() {}

func (CostData) IsBucketData() {}

func (DomainQualityData) IsBucketData() {}

func (HeartbeatData) IsBucketData() {}

func (LiveActivityData) IsBucketData() {}

func (LogsData) IsBucketData() {}

func (PostgresData) IsBucketData() {}

func (ReliabilityData) IsBucketData() {}

func (SecurityData) IsBucketData() {}

func (VMStorageData) IsBucketData() {}

func (UsageData) IsBucketData() {}
