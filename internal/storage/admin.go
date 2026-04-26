package storage

import (
	"context"
	"fmt"

	database "cloud.google.com/go/spanner/admin/database/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Setup ensures the Spanner instance, database and schema all exist. It is
// idempotent, so it is safe to run on every startup or from an init container.
// Against the emulator it creates everything from scratch; against real
// Spanner it no-ops when the resources already exist.
func Setup(ctx context.Context, project, instanceID, databaseID string) error {
	if err := ensureInstance(ctx, project, instanceID); err != nil {
		return err
	}
	return ensureDatabase(ctx, project, instanceID, databaseID, SchemaDDL())
}

func ensureInstance(ctx context.Context, project, instanceID string) error {
	admin, err := instance.NewInstanceAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("instance admin client: %w", err)
	}
	defer admin.Close()

	name := fmt.Sprintf("projects/%s/instances/%s", project, instanceID)
	_, err = admin.GetInstance(ctx, &instancepb.GetInstanceRequest{Name: name})
	if err == nil {
		return nil
	}
	if status.Code(err) != codes.NotFound {
		return fmt.Errorf("get instance: %w", err)
	}

	op, err := admin.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     "projects/" + project,
		InstanceId: instanceID,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", project),
			DisplayName: instanceID,
			NodeCount:   1,
		},
	})
	if err != nil {
		return fmt.Errorf("create instance: %w", err)
	}
	if _, err := op.Wait(ctx); err != nil {
		return fmt.Errorf("await instance creation: %w", err)
	}
	return nil
}

func ensureDatabase(ctx context.Context, project, instanceID, databaseID string, ddl []string) error {
	admin, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("database admin client: %w", err)
	}
	defer admin.Close()

	dbName := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, instanceID, databaseID)
	_, err = admin.GetDatabase(ctx, &databasepb.GetDatabaseRequest{Name: dbName})
	if err == nil {
		return nil
	}
	if status.Code(err) != codes.NotFound {
		return fmt.Errorf("get database: %w", err)
	}

	op, err := admin.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          fmt.Sprintf("projects/%s/instances/%s", project, instanceID),
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", databaseID),
		ExtraStatements: ddl,
	})
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	if _, err := op.Wait(ctx); err != nil {
		return fmt.Errorf("await database creation: %w", err)
	}
	return nil
}
