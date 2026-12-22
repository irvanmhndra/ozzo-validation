// Copyright 2016 Qiang Xue, Google LLC. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMultipleOf(t *testing.T) {
	r := MultipleOf(10)
	assert.Equal(t, "must be multiple of 10", r.Validate(11).Error())
	assert.Equal(t, nil, r.Validate(20))
	assert.Equal(t, "cannot convert float32 to int64", r.Validate(float32(20)).Error())

	r2 := MultipleOf("some string ....")
	assert.Equal(t, "type not supported: string", r2.Validate(10).Error())

	r3 := MultipleOf(uint(10))
	assert.Equal(t, "must be multiple of 10", r3.Validate(uint(11)).Error())
	assert.Equal(t, nil, r3.Validate(uint(20)))
	assert.Equal(t, "cannot convert float32 to uint64", r3.Validate(float32(20)).Error())
}

func TestMultipleOfPointers(t *testing.T) {
	valid, invalid, validUint, invalidUint := 20, 11, uint(20), uint(11)
	validPtr := &valid
	var nilInt *int

	assert.NoError(t, MultipleOf(10).Validate(&valid))
	assert.NoError(t, MultipleOf(10).Validate(&validPtr))
	assert.EqualError(t, MultipleOf(10).Validate(&invalid), "must be multiple of 10")
	assert.NoError(t, MultipleOf(uint(10)).Validate(&validUint))
	assert.EqualError(t, MultipleOf(uint(10)).Validate(&invalidUint), "must be multiple of 10")

	// nil and empty values are valid, as for the other rules
	assert.NoError(t, MultipleOf(10).Validate(nil))
	assert.NoError(t, MultipleOf(10).Validate(nilInt))
	assert.NoError(t, MultipleOf(10).Validate(0))
	assert.NoError(t, MultipleOf(10).Validate(sql.NullInt64{}))
	assert.NoError(t, MultipleOf(10).Validate(sql.NullInt64{Int64: 20, Valid: true}))
	assert.EqualError(t, MultipleOf(10).Validate(sql.NullInt64{Int64: 11, Valid: true}), "must be multiple of 10")
}

func TestMultipleOfPointerField(t *testing.T) {
	type order struct{ Quantity *int }
	validate := func(o order) error {
		return ValidateStruct(&o, Field(&o.Quantity, MultipleOf(5)))
	}
	ten, seven := 10, 7

	assert.NoError(t, validate(order{Quantity: &ten}))
	assert.NoError(t, validate(order{}))
	assert.EqualError(t, validate(order{Quantity: &seven}), "Quantity: must be multiple of 5.")
}

func TestMultipleOfZero(t *testing.T) {
	assert.EqualError(t, MultipleOf(0).Validate(4), "multiple of base must not be zero")
	assert.EqualError(t, MultipleOf(uint(0)).Validate(uint(4)), "multiple of base must not be zero")
	assert.Nil(t, MultipleOf(10).Validate(20))
}

func TestMultipleOfNilBase(t *testing.T) {
	var err error
	assert.NotPanics(t, func() { err = MultipleOf(nil).Validate(4) })
	assert.EqualError(t, err, "type not supported: <nil>")
}

func Test_MultipleOf_Error(t *testing.T) {
	r := MultipleOf(10)
	assert.Equal(t, "must be multiple of 10", r.Validate(3).Error())

	r = r.Error("some error string ...")
	assert.Equal(t, "some error string ...", r.err.Message())
}

func TestMultipleOfRule_ErrorObject(t *testing.T) {
	r := MultipleOf(10)
	err := NewError("code", "abc")
	r = r.ErrorObject(err)

	assert.Equal(t, err, r.err)
	assert.Equal(t, err.Code(), r.err.Code())
	assert.Equal(t, err.Message(), r.err.Message())
}
