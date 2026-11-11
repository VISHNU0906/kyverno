package compiler

import (
	"testing"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
)

func TestVariablesProviderRegisterFieldTwice(t *testing.T) {
	env, err := NewBaseEnv()
	require.NoError(t, err)
	provider := NewVariablesProvider(env.CELTypeProvider())
	provider.RegisterField("count", types.IntType)
	provider.RegisterField("other", types.BoolType)
	provider.RegisterField("count", types.StringType)

	names, found := provider.FindStructFieldNames(VariablesType.DeclaredTypeName())
	assert.True(t, found)
	assert.Equal(t, []string{"count", "other"}, names)

	fieldType, found := provider.FindStructFieldType(VariablesType.DeclaredTypeName(), "count")
	assert.True(t, found)
	assert.Equal(t, types.StringType, fieldType.Type)
}

func TestCompileVariablesDuplicateNames(t *testing.T) {
	env, err := NewBaseEnv()
	require.NoError(t, err)
	provider := NewVariablesProvider(env.CELTypeProvider())
	env, err = env.Extend(
		cel.Variable(VariablesKey, VariablesType),
		cel.CustomTypeProvider(provider),
	)
	require.NoError(t, err)

	_, errs := CompileVariables(nil, env, provider, []admissionregistrationv1.Variable{{
		Name:       "count",
		Expression: `1`,
	}, {
		Name:       "count",
		Expression: `"one"`,
	}}...)
	require.Empty(t, errs)

	names, found := provider.FindStructFieldNames(VariablesType.DeclaredTypeName())
	assert.True(t, found)
	assert.Equal(t, []string{"count"}, names)

	fieldType, found := provider.FindStructFieldType(VariablesType.DeclaredTypeName(), "count")
	assert.True(t, found)
	assert.Equal(t, types.StringType, fieldType.Type)
}
