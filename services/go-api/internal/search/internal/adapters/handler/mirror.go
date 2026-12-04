package handler

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/music"
	"reflect"
)

func mirror[Dst, Src any](src Src) Dst {
	var dst Dst
	copyValue(reflect.ValueOf(&dst).Elem(), reflect.ValueOf(src))
	return dst
}

var trackLengthType = reflect.TypeFor[music.TrackLength]()

var providerType = reflect.TypeFor[domain.Provider]()

func copyValue(dst, src reflect.Value) {
	if src.Type() == providerType {
		dst.SetInt(int64(wireProviderNumber(domain.Provider(src.String()))))
		return
	}
	if src.Type() == trackLengthType {
		dst.SetInt(src.MethodByName("WholeSeconds").Call(nil)[0].Int())
		return
	}
	kind := src.Kind()
	if kind == reflect.Struct {
		for i := range dst.NumField() {
			copyValue(dst.Field(i), src.FieldByName(dst.Type().Field(i).Name))
		}
		return
	}
	if kind == reflect.Slice {
		copySlice(dst, src)
		return
	}
	if kind == reflect.Pointer {
		copyPointer(dst, src)
		return
	}
	dst.Set(src.Convert(dst.Type()))
}

func copySlice(dst, src reflect.Value) {
	if src.IsNil() {
		return
	}
	dst.Set(reflect.MakeSlice(dst.Type(), src.Len(), src.Len()))
	for i := range src.Len() {
		copyValue(dst.Index(i), src.Index(i))
	}
}

func copyPointer(dst, src reflect.Value) {
	if src.IsNil() {
		return
	}
	dst.Set(reflect.New(dst.Type().Elem()))
	copyValue(dst.Elem(), src.Elem())
}
