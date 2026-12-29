package httpc

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strconv"
	"strings"
)

func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

func scanReply(reply []byte, v any) error {
	if len(reply) == 0 || v == nil {
		return nil
	}
	val := reflect.ValueOf(v)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return errors.New("v must be a non-nil pointer")
	}

	elemVal := val.Elem()
	switch elemVal.Kind() {
	case reflect.String:
		elemVal.SetString(string(reply))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, _ := strconv.ParseInt(string(reply), 10, 64)
		elemVal.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, _ := strconv.ParseUint(string(reply), 10, 64)
		elemVal.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, _ := strconv.ParseFloat(string(reply), 64)
		elemVal.SetFloat(f)
	case reflect.Slice, reflect.Array:
		if elemVal.Type().Elem().Kind() == reflect.Uint8 {
			elemVal.SetBytes(reply)
		}
	default:
		if writer, ok := v.(io.Writer); ok {
			reader := strings.NewReader(string(reply))
			_, err := io.Copy(writer, reader)
			if err != nil {
				return err
			}
			return nil
		}
		// 尝试JSON反序列化到结构体
		return json.Unmarshal(reply, v)
	}
	return nil
}
