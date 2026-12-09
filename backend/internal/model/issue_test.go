package model_test

import (
	"encoding/json"
	"testing"

	"github.com/ali-samuel/ally/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOptionalStringUnmarshal(t *testing.T) {
	t.Run("omitted fields remain unset", func(t *testing.T) {
		var request model.UpdateIssueRequest

		err := json.Unmarshal([]byte(`{}`), &request)

		require.NoError(t, err)
		assert.False(t, request.AssigneeID.Set)
		assert.False(t, request.DueDate.Set)
	})

	t.Run("null fields are set with nil values", func(t *testing.T) {
		var request model.UpdateIssueRequest

		err := json.Unmarshal(
			[]byte(`{"assignee_id":null,"due_date":null}`),
			&request,
		)

		require.NoError(t, err)
		assert.True(t, request.AssigneeID.Set)
		assert.Nil(t, request.AssigneeID.Value)
		assert.True(t, request.DueDate.Set)
		assert.Nil(t, request.DueDate.Value)
	})

	t.Run("string fields retain their values", func(t *testing.T) {
		var request model.UpdateIssueRequest

		err := json.Unmarshal(
			[]byte(`{"assignee_id":"123e4567-e89b-12d3-a456-426614174000","due_date":"2026-12-15"}`),
			&request,
		)

		require.NoError(t, err)
		require.NotNil(t, request.AssigneeID.Value)
		require.NotNil(t, request.DueDate.Value)
		assert.Equal(t, "123e4567-e89b-12d3-a456-426614174000", *request.AssigneeID.Value)
		assert.Equal(t, "2026-12-15", *request.DueDate.Value)
	})

	t.Run("whitespace around null is accepted", func(t *testing.T) {
		var optional model.OptionalString

		err := optional.UnmarshalJSON([]byte("  null  "))

		require.NoError(t, err)
		assert.True(t, optional.Set)
		assert.Nil(t, optional.Value)
	})
}
