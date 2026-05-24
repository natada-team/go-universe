package redis

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestRedisClient(t *testing.T) {
	t.Run("Full test Redis", func(t *testing.T) {
		// === Init Redis Client
		s := NewRedisClient(
			"localhost", 6379, "default", "password", 0,
		)

		// === Set
		type object struct {
			ID   int
			Name string
		}

		var (
			varBytes  = []byte("this is bytes")
			varBool   = true
			varFloat  = float64(123.456)
			varInt    = int64(100)
			varString = "this is string"
			varObject = object{
				ID:   1,
				Name: "name",
			}
			varSliceObject = []object{
				{ID: 1, Name: "name"},
			}
			varMap = map[string]interface{}{
				"text":   "any text",
				"amount": float64(123.45),
			}
			ctx = context.Background()
			err error
		)

		err = s.Set(ctx, "keyVarBytes", varBytes, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarBytes':%v, with err: %+v", varBytes, err)
			return
		}
		err = s.Set(ctx, "keyVarBool", varBool, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarBool':%v, with err: %+v", varBool, err)
			return
		}
		err = s.Set(ctx, "keyVarFloat", varFloat, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarFloat':%v, with err: %+v", varFloat, err)
			return
		}
		err = s.Set(ctx, "keyVarInt", varInt, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarInt':%v, with err: %+v", varInt, err)
			return
		}
		err = s.Set(ctx, "keyVarString", varString, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarString':%v, with err: %+v", varString, err)
			return
		}
		err = s.Set(ctx, "keyVarObject", varObject, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarObject':%v, with err: %+v", varObject, err)
			return
		}
		err = s.Set(ctx, "keyVarSliceObject", varSliceObject, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarSliceObject':%v, with err: %+v", varSliceObject, err)
			return
		}
		err = s.Set(ctx, "keyVarMap", varMap, 0)
		if err != nil {
			t.Errorf("Failed to set 'keyVarMap':%v, with err: %+v", varMap, err)
			return
		}
		err = s.Set(ctx, "keyVarObjectWantDeleted", varObject, 5*time.Minute)
		if err != nil {
			t.Errorf("Failed to set 'keyVarObjectWantDeleted':%v, with err: %+v", varObject, err)
			return
		}
		err = s.Set(ctx, "keyVarObjectWithExpired", varObject, 5*time.Minute)
		if err != nil {
			t.Errorf("Failed to set 'keyVarObjectWithExpired':%v, with err: %+v", varObject, err)
			return
		}

		// === Get with Assertions
		var (
			resBytes       []byte
			resBool        bool
			resFloat       float64
			resInt         int64
			resString      string
			resObject      object
			resSliceObject []object
			resMap         map[string]interface{}
		)

		resBytes, err = s.Get(ctx, "keyVarBytes")
		if err != nil {
			t.Errorf("Failed to get 'keyVarBytes', with err:%+v", err)
		}
		if !reflect.DeepEqual(resBytes, varBytes) {
			t.Errorf("'keyVarBytes' want:%+v, got: %+v", string(varBytes), string(resBytes))
		}

		resBool, err = s.GetBool(ctx, "keyVarBool")
		if err != nil {
			t.Errorf("Failed to get 'keyVarBool', with err:%+v", err)
		}
		if !reflect.DeepEqual(resBool, varBool) {
			t.Errorf("'keyVarBool' want:%+v, got: %+v", varBool, resBool)
		}

		resFloat, err = s.GetFloat(ctx, "keyVarFloat")
		if err != nil {
			t.Errorf("Failed to get 'keyVarFloat', with err:%+v", err)
		}
		if !reflect.DeepEqual(resFloat, varFloat) {
			t.Errorf("'keyVarFloat' want:%+v, got: %+v", varFloat, resFloat)
		}

		resInt, err = s.GetInt(ctx, "keyVarInt")
		if err != nil {
			t.Errorf("Failed to get 'keyVarInt', with err:%+v", err)
		}
		if !reflect.DeepEqual(resInt, varInt) {
			t.Errorf("'keyVarInt' want:%+v, got: %+v", varInt, resInt)
		}

		resString, err = s.GetString(ctx, "keyVarString")
		if err != nil {
			t.Errorf("Failed to get 'keyVarString', with err:%+v", err)
		}
		if !reflect.DeepEqual(resString, varString) {
			t.Errorf("'keyVarString' want:%+v, got: %+v", varString, resString)
		}

		err = s.GetObject(ctx, "keyVarObject", &resObject)
		if err != nil {
			t.Errorf("Failed to get 'keyVarObject', with err:%+v", err)
		}
		if !reflect.DeepEqual(resObject, varObject) {
			t.Errorf("'keyVarObject' want:%+v, got: %+v", varObject, resObject)
		}

		err = s.GetObject(ctx, "keyVarSliceObject", &resSliceObject)
		if err != nil {
			t.Errorf("Failed to get 'keyVarSliceObject', with err:%+v", err)
		}
		if !reflect.DeepEqual(resSliceObject, varSliceObject) {
			t.Errorf("'keyVarSliceObject' want:%+v, got: %+v", varSliceObject, resSliceObject)
		}

		err = s.GetObject(ctx, "keyVarMap", &resMap)
		if err != nil {
			t.Errorf("Failed to get 'keyVarMap', with err:%+v", err)
		}
		if !reflect.DeepEqual(resMap, varMap) {
			t.Errorf("'keyVarMap' want:%+v, got: %+v", varMap, resMap)
		}

		// === Delete
		err = s.Delete(ctx, "keyVarObjectWantDeleted")
		if err != nil {
			t.Errorf("Failed to delete 'keyVarObjectWantDeleted', with err:%+v", err)
		}

		// === Exists
		exists := s.Exists(ctx, "keyVarObject")
		if exists != true {
			t.Errorf("Failed to check exists 'keyVarObject'")
		}

		// === Remaining Time
		remainingTime := s.RemainingTime(ctx, "keyVarObjectWithExpired")
		if remainingTime < 0 {
			t.Errorf("Failed to check remaining time 'keyVarObjectWithExpired'")
		}
	})
}
