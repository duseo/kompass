package storage

// schemaDDL is the Cloud Spanner schema for Kompass. It is intentionally small
// but demonstrates several Spanner features:
//
//   - commit-timestamp columns (UpdatedAt, CheckedAt) written server-side;
//   - an interleaved child table (HealthChecks in Services) for locality;
//   - secondary indexes (ServicesByOwner, DependenciesByChild).
var schemaDDL = []string{
	`CREATE TABLE Services (
		ServiceID STRING(128) NOT NULL,
		Name      STRING(256) NOT NULL,
		Owner     STRING(256),
		Version   STRING(64),
		Endpoint  STRING(512),
		Health    STRING(256),
		UpdatedAt TIMESTAMP NOT NULL OPTIONS (allow_commit_timestamp=true),
	) PRIMARY KEY (ServiceID)`,

	`CREATE INDEX ServicesByOwner ON Services(Owner)`,

	`CREATE TABLE HealthChecks (
		ServiceID STRING(128) NOT NULL,
		CheckedAt TIMESTAMP NOT NULL OPTIONS (allow_commit_timestamp=true),
		Status    STRING(16) NOT NULL,
		LatencyMS INT64 NOT NULL,
	) PRIMARY KEY (ServiceID, CheckedAt DESC),
	  INTERLEAVE IN PARENT Services ON DELETE CASCADE`,

	`CREATE TABLE Dependencies (
		ParentService STRING(128) NOT NULL,
		ChildService  STRING(128) NOT NULL,
	) PRIMARY KEY (ParentService, ChildService)`,

	`CREATE INDEX DependenciesByChild ON Dependencies(ChildService)`,
}

// SchemaDDL returns a copy of the schema statements, in dependency order.
func SchemaDDL() []string {
	out := make([]string, len(schemaDDL))
	copy(out, schemaDDL)
	return out
}
