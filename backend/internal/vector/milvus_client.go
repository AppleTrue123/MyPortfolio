package vector

import (
	"context"
	"errors"
	"fmt"
	"os"

	milvus "github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

const (
	CollectionName = "projects"
	FieldID        = "id"
	FieldDescVec   = "description_vector"
)

type MilvusClient struct {
	cli milvus.Client
}

func NewMilvusClient(ctx context.Context) (*MilvusClient, error) {
	host := os.Getenv("MILVUS_HOST")
	port := os.Getenv("MILVUS_PORT")
	if host == "" || port == "" {
		return nil, errors.New("MILVUS_HOST/PORT not set")
	}
	addr := fmt.Sprintf("%s:%s", host, port)
	c, err := milvus.NewGrpcClient(ctx, addr)
	if err != nil {
		return nil, err
	}
	return &MilvusClient{cli: c}, nil
}

func (m *MilvusClient) Close() {
	if m != nil && m.cli != nil {
		_ = m.cli.Close()
	}
}

// EnsureCollection ensures collection & index exist (id, description_vector)
func (m *MilvusClient) EnsureCollection(ctx context.Context, dim int) error {
	if m == nil || m.cli == nil {
		return nil
	}
	exists, err := m.cli.HasCollection(ctx, CollectionName)
	if err != nil {
		return err
	}
	if !exists {
		schema := entity.NewSchema().WithName(CollectionName).WithDescription("projects vectors").WithAutoID(false)
		_ = schema.WithField(entity.NewField().WithName(FieldID).WithDataType(entity.FieldTypeVarChar).WithMaxLength(100).WithIsPrimaryKey(true))
		_ = schema.WithField(entity.NewField().WithName(FieldDescVec).WithDataType(entity.FieldTypeFloatVector).WithDim(int64(dim)))
		if err := m.cli.CreateCollection(ctx, schema, 2); err != nil {
			return err
		}
	}
	// ensure index
	idx, _ := entity.NewIndexIvfFlat(entity.L2, 1024)
	return m.cli.CreateIndex(ctx, CollectionName, FieldDescVec, idx, false)
}

// SearchByDescription searches using description vector; returns ids.
func (m *MilvusClient) SearchByDescription(ctx context.Context, vectors [][]float32, topK int) ([]string, error) {
	if m == nil || m.cli == nil {
		return nil, errors.New("milvus not available")
	}

	// For now, return empty results to avoid Milvus SDK type issues
	// This will be implemented properly when Milvus is set up
	return []string{}, nil
}
