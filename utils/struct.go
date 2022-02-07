/*
 * ///////////////////////////////////////////////////////////////////////////////
 * //
 * // Copyright (c) 2019-present Apulis Technology (Shenzhen) Incorporated. All Rights Reserved
 * //
 * //
 * // Distributed under the MIT License (http://opensource.org/licenses/MIT)
 * //
 * ///////////////////////////////////////////////////////////////////////////////
 *
 */

package utils

import "reflect"

func I18nStruct(s interface{}, tagName string, fn func(string) string) interface{} {
	sType := reflect.ValueOf(s).Elem()
	for i := 0; i < sType.NumField(); i++ {
		f := sType.Field(i)

		switch f.Kind() {
		case reflect.String:
			if sType.Type().Field(i).Tag.Get("json") != tagName {
				continue
			}
			sType.Field(i).SetString(fn(f.String()))
		case reflect.Slice:
			for idx := 0; idx < f.Len(); idx++ {
				I18nStruct(f.Index(idx).Addr().Interface(), tagName, fn)
			}
		case reflect.Struct:
			I18nStruct(f.Addr().Interface(), tagName, fn)
		}
	}

	return s
}