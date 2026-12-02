package targetadapters_test

import (
	"testing"

	"github.com/faustbrian/go-cloudevents"
	cloudaudit "github.com/faustbrian/go-cloudevents/adapters/audit/v2"
	cloudcorrelation "github.com/faustbrian/go-cloudevents/adapters/correlation"
	cloudeventsourcing "github.com/faustbrian/go-cloudevents/adapters/event-sourcing/v2"
	cloudjsonschema "github.com/faustbrian/go-cloudevents/adapters/jsonschema/v2"
	cloudkafka "github.com/faustbrian/go-cloudevents/adapters/kafka"
	cloudoutbox "github.com/faustbrian/go-cloudevents/adapters/outbox/v2"
	cloudqueue "github.com/faustbrian/go-cloudevents/adapters/queue/v2"
	cloudrabbitstream "github.com/faustbrian/go-cloudevents/adapters/rabbitstream"
	cloudregistry "github.com/faustbrian/go-cloudevents/adapters/schema-registry/v3"
	cloudtelemetry "github.com/faustbrian/go-cloudevents/adapters/telemetry"
	cloudtenancy "github.com/faustbrian/go-cloudevents/adapters/tenancy/v2"
	cloudworkflow "github.com/faustbrian/go-cloudevents/adapters/workflow/v2"
)

func TestTargetAdaptersExposeIndependentIntegrationBoundaries(t *testing.T) {
	t.Parallel()

	var _ cloudevents.SchemaValidator = cloudjsonschema.Validator{}
	var _ cloudevents.SchemaValidator = cloudregistry.JSONSchemaValidator{}

	if cloudaudit.ErrInvalidInput != cloudcorrelation.ErrInvalidInput || //nolint:errorlint // the adapters must re-export the identical error values
		cloudcorrelation.ErrInvalidInput != cloudevents.ErrInvalidAdapterInput || //nolint:errorlint // the adapters must re-export the identical error values
		cloudtenancy.ErrUntrustedMetadata != cloudevents.ErrUntrustedMetadata || //nolint:errorlint // the adapters must re-export the identical error values
		cloudkafka.ErrMetadataCollision != cloudevents.ErrMetadataCollision { //nolint:errorlint // the adapters must re-export the identical error values
		t.Fatal("target adapters do not share the canonical CloudEvents adapter errors")
	}

	_ = cloudeventsourcing.ToCloudEvent
	_ = cloudoutbox.ToCloudEvent
	_ = cloudqueue.ToCloudEvent
	_ = cloudrabbitstream.Encode
	_ = cloudtelemetry.InjectTraceContext
	_ = cloudworkflow.ToCloudEvent
}
