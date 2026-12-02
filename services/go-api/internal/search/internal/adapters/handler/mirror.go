package handler

import "reflect"

func mirror[Dst, Src any](src Src) Dst {
	var dst Dst
	copyValue(reflect.ValueOf(&dst).Elem(), reflect.ValueOf(src))
	return dst
}

func copyValue(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Struct:
		for i := range dst.NumField() {
			copyValue(dst.Field(i), src.FieldByName(dst.Type().Field(i).Name))
		}
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		dst.Set(reflect.MakeSlice(dst.Type(), src.Len(), src.Len()))
		for i := range src.Len() {
			copyValue(dst.Index(i), src.Index(i))
		}
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		dst.Set(reflect.New(dst.Type().Elem()))
		copyValue(dst.Elem(), src.Elem())
	default:
		dst.Set(src.Convert(dst.Type()))
	}
}
