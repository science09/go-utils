/*
 * ///////////////////////////////////////////////////////////////////////////////
 * //
 * // Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
 * //
 * //
 * // Distributed under the MIT License (http://opensource.org/licenses/MIT)
 * //
 * ///////////////////////////////////////////////////////////////////////////////
 *
 */

package utils

import (
	"reflect"

	"github.com/apulisai/sdk/go-utils/logging"
)

func I18nStruct(s interface{}, tagName string, desTag string,fn func(string) string) interface{} {
	sType := reflect.ValueOf(s).Elem()
	for i := 0; i < sType.NumField(); i++ {
		f := sType.Field(i)

		switch f.Kind() {
		case reflect.String:
			if sType.Type().Field(i).Tag.Get("json") != tagName {
				continue
			}
			for j := 0; j < sType.NumField(); j++ {
				logging.Debug().Str("eachFieldValue", sType.Type().Field(j).Tag.Get("json")).Msg("checking each desTag")
				if sType.Type().Field(j).Tag.Get("json") == desTag {
					logging.Debug().Str("desTag", sType.Type().Field(j).Tag.Get("json")).Msg("checking desTag")
					action := reflect.ValueOf(sType.Field(i).Interface())
					logging.Debug().Str("value", action.String()).Msg("checking desTag value")
					sType.Field(j).SetString(fn(action.String()))
				}
			}
		case reflect.Slice:
			for idx := 0; idx < f.Len(); idx++ {
				I18nStruct(f.Index(idx).Addr().Interface(), tagName, desTag,fn)
			}
		case reflect.Struct:
			I18nStruct(f.Addr().Interface(), tagName, desTag,fn)
		}
	}

	return s
}