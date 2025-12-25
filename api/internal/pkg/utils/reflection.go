package utils

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/12/22 09:38
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 反射库包
 *
 */

// MapToStruct 辅助函数：将 map 转换为结构体（增强版）
func MapToStruct[T any](data interface{}) (T, error) {
	var result T
	resultType := reflect.TypeOf(result)

	// 如果 T 本身不是结构体，直接返回
	if resultType.Kind() != reflect.Struct {
		return result, fmt.Errorf("目标类型必须是结构体，实际是 %v", resultType.Kind())
	}

	// 准备一个map来存储转换后的数据
	var sourceMap map[string]interface{}

	switch v := data.(type) {
	case map[string]string:
		sourceMap = make(map[string]interface{})
		for key, value := range v {
			sourceMap[key] = value
		}
	case map[string]interface{}:
		sourceMap = v
	case nil:
		// 空map直接返回零值
		return result, nil
	default:
		// 尝试通过JSON序列化转换
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			var zero T
			return zero, fmt.Errorf("不支持的数据类型: %T, 且无法JSON序列化: %w", data, err)
		}

		var tempMap map[string]interface{}
		if err := json.Unmarshal(jsonBytes, &tempMap); err != nil {
			var zero T
			return zero, fmt.Errorf("无法将数据转换为map: %w", err)
		}
		sourceMap = tempMap
	}

	// 使用反射直接设置字段值
	err := fillStruct(&result, sourceMap)
	if err != nil {
		var zero T
		return zero, err
	}

	return result, nil
}

// fillStruct 使用反射填充结构体
func fillStruct(target interface{}, data map[string]interface{}) error {
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr || targetValue.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("目标必须是指向结构体的指针")
	}

	targetValue = targetValue.Elem()
	targetType := targetValue.Type()

	// 遍历结构体所有字段
	for i := 0; i < targetValue.NumField(); i++ {
		field := targetType.Field(i)
		fieldValue := targetValue.Field(i)

		// 跳过不可设置的字段
		if !field.IsExported() {
			continue
		}

		// 获取json tag
		jsonTag := field.Tag.Get("json")
		fieldName := field.Name

		// 确定map中的key名
		var mapKey string
		if jsonTag != "" {
			// 处理omitempty等选项
			if idx := strings.Index(jsonTag, ","); idx != -1 {
				jsonTag = jsonTag[:idx]
			}
			if jsonTag == "-" {
				continue // 跳过该字段
			}
			mapKey = jsonTag
		} else {
			// 默认使用字段名的小写
			mapKey = strings.ToLower(fieldName)
		}

		// 从map中获取值
		mapValue, exists := data[mapKey]
		if !exists {
			// 尝试不区分大小写查找
			for key := range data {
				if strings.EqualFold(key, mapKey) {
					mapValue = data[key]
					exists = true
					break
				}
			}
			if !exists {
				continue // 跳过不存在的字段
			}
		}

		// 处理nil值
		if mapValue == nil {
			// 对于指针类型，设置为nil；对于值类型，保持零值
			if fieldValue.Kind() == reflect.Ptr {
				fieldValue.Set(reflect.Zero(fieldValue.Type()))
			}
			continue
		}

		// 设置字段值
		err := setFieldValue(fieldValue, mapValue, field.Type)
		if err != nil {
			return fmt.Errorf("字段 %s 赋值失败: %w", fieldName, err)
		}
	}

	return nil
}

// setFieldValue 设置字段值，支持类型转换
func setFieldValue(field reflect.Value, value interface{}, fieldType reflect.Type) error {
	if value == nil {
		// nil值保持零值
		return nil
	}

	// 特殊处理："null"字符串应该被当作nil处理
	if strVal, ok := value.(string); ok && strVal == "null" {
		if field.Kind() == reflect.Ptr {
			field.Set(reflect.Zero(field.Type()))
		}
		return nil
	}

	val := reflect.ValueOf(value)
	valType := val.Type()

	// 如果类型完全匹配，直接设置
	if valType.AssignableTo(fieldType) {
		field.Set(val)
		return nil
	}

	// 如果字段是指针，但值不是指针
	if fieldType.Kind() == reflect.Ptr {
		// 如果值是nil，设置指针为nil
		if val.Kind() == reflect.Ptr && val.IsNil() {
			field.Set(reflect.Zero(fieldType))
			return nil
		}

		// 创建新的指针实例
		if field.IsNil() {
			field.Set(reflect.New(fieldType.Elem()))
		}

		// 递归设置指针指向的值
		if val.Kind() == reflect.Ptr {
			return setFieldValue(field.Elem(), val.Elem().Interface(), fieldType.Elem())
		}
		return setFieldValue(field.Elem(), value, fieldType.Elem())
	}

	// 如果值是指针，但字段不是指针
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			// nil指针，字段保持零值
			return nil
		}
		// 获取指针指向的值
		return setFieldValue(field, val.Elem().Interface(), fieldType)
	}

	// 类型转换逻辑
	switch fieldType.Kind() {
	case reflect.String:
		switch v := value.(type) {
		case string:
			field.SetString(v)
		case fmt.Stringer:
			field.SetString(v.String())
		default:
			field.SetString(fmt.Sprintf("%v", v))
		}

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var intVal int64

		switch v := value.(type) {
		case int:
			intVal = int64(v)
		case int8:
			intVal = int64(v)
		case int16:
			intVal = int64(v)
		case int32:
			intVal = int64(v)
		case int64:
			intVal = v
		case float32:
			intVal = int64(v)
		case float64:
			intVal = int64(v)
		case string:
			// 处理空字符串
			if v == "" {
				field.SetInt(0)
				return nil
			}
			parsed, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return fmt.Errorf("无法将字符串 %q 转换为整数: %w", v, err)
			}
			intVal = parsed
		case bool:
			if v {
				intVal = 1
			}
		case json.Number:
			parsed, err := v.Int64()
			if err != nil {
				return fmt.Errorf("无法将 JSON Number %q 转换为整数: %w", v, err)
			}
			intVal = parsed
		default:
			// 尝试通过fmt.Sprintf转换
			str := fmt.Sprintf("%v", v)
			if str == "" {
				field.SetInt(0)
				return nil
			}
			parsed, err := strconv.ParseInt(str, 10, 64)
			if err != nil {
				return fmt.Errorf("无法将 %T(%v) 转换为整数: %w", value, value, err)
			}
			intVal = parsed
		}

		// 检查溢出
		if fieldType.Kind() != reflect.Int64 {
			bitSize := fieldType.Bits()
			maxVal := int64(1<<(bitSize-1) - 1)
			minVal := -int64(1 << (bitSize - 1))
			if intVal > maxVal || intVal < minVal {
				return fmt.Errorf("数值 %d 超出 %v 的范围", intVal, fieldType)
			}
		}

		field.SetInt(intVal)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var uintVal uint64

		switch v := value.(type) {
		case uint:
			uintVal = uint64(v)
		case uint8:
			uintVal = uint64(v)
		case uint16:
			uintVal = uint64(v)
		case uint32:
			uintVal = uint64(v)
		case uint64:
			uintVal = v
		case int, int8, int16, int32, int64:
			intVal := reflect.ValueOf(v).Int()
			if intVal < 0 {
				return fmt.Errorf("负值 %d 无法转换为无符号整数", intVal)
			}
			uintVal = uint64(intVal)
		case float32, float64:
			floatVal := reflect.ValueOf(v).Float()
			if floatVal < 0 {
				return fmt.Errorf("负值 %f 无法转换为无符号整数", floatVal)
			}
			uintVal = uint64(floatVal)
		case string:
			// 处理空字符串
			if v == "" {
				field.SetUint(0)
				return nil
			}
			parsed, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return fmt.Errorf("无法将字符串 %q 转换为无符号整数: %w", v, err)
			}
			uintVal = parsed
		case bool:
			if v {
				uintVal = 1
			}
		case json.Number:
			parsed, err := strconv.ParseUint(v.String(), 10, 64)
			if err != nil {
				return fmt.Errorf("无法将 JSON Number %q 转换为无符号整数: %w", v, err)
			}
			uintVal = parsed
		default:
			// 尝试通过fmt.Sprintf转换
			str := fmt.Sprintf("%v", v)
			if str == "" {
				field.SetUint(0)
				return nil
			}
			parsed, err := strconv.ParseUint(str, 10, 64)
			if err != nil {
				return fmt.Errorf("无法将 %T(%v) 转换为无符号整数: %w", value, value, err)
			}
			uintVal = parsed
		}

		field.SetUint(uintVal)

	case reflect.Float32, reflect.Float64:
		var floatVal float64

		switch v := value.(type) {
		case float32:
			floatVal = float64(v)
		case float64:
			floatVal = v
		case int, int8, int16, int32, int64:
			floatVal = float64(reflect.ValueOf(v).Int())
		case uint, uint8, uint16, uint32, uint64:
			floatVal = float64(reflect.ValueOf(v).Uint())
		case string:
			// 处理空字符串
			if v == "" {
				field.SetFloat(0)
				return nil
			}
			parsed, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return fmt.Errorf("无法将字符串 %q 转换为浮点数: %w", v, err)
			}
			floatVal = parsed
		case bool:
			if v {
				floatVal = 1.0
			}
		case json.Number:
			parsed, err := v.Float64()
			if err != nil {
				return fmt.Errorf("无法将 JSON Number %q 转换为浮点数: %w", v, err)
			}
			floatVal = parsed
		default:
			// 尝试通过fmt.Sprintf转换
			str := fmt.Sprintf("%v", v)
			if str == "" {
				field.SetFloat(0)
				return nil
			}
			parsed, err := strconv.ParseFloat(str, 64)
			if err != nil {
				return fmt.Errorf("无法将 %T(%v) 转换为浮点数: %w", value, value, err)
			}
			floatVal = parsed
		}

		field.SetFloat(floatVal)

	case reflect.Bool:
		var boolVal bool

		switch v := value.(type) {
		case bool:
			boolVal = v
		case string:
			// 处理空字符串
			if v == "" {
				field.SetBool(false)
				return nil
			}
			// 处理 "null" 字符串
			if v == "null" {
				field.SetBool(false)
				return nil
			}
			parsed, err := strconv.ParseBool(v)
			if err != nil {
				// 尝试其他常见表示
				lower := strings.ToLower(v)
				boolVal = (lower == "1" || lower == "true" || lower == "yes" || lower == "on" || lower == "t")
			} else {
				boolVal = parsed
			}
		case int, int8, int16, int32, int64:
			boolVal = reflect.ValueOf(v).Int() != 0
		case uint, uint8, uint16, uint32, uint64:
			boolVal = reflect.ValueOf(v).Uint() != 0
		case float32, float64:
			boolVal = reflect.ValueOf(v).Float() != 0
		default:
			boolVal = !reflect.ValueOf(v).IsZero()
		}

		field.SetBool(boolVal)

	case reflect.Struct:
		// 特殊处理 time.Time
		if fieldType == reflect.TypeOf(time.Time{}) {
			switch v := value.(type) {
			case time.Time:
				field.Set(reflect.ValueOf(v))
			case string:
				// 处理空字符串和"null"
				if v == "" || v == "null" || v == "NULL" {
					// 保持零值
					return nil
				}

				// 尝试常见时间格式
				formats := []string{
					time.RFC3339,
					time.RFC3339Nano,
					"2006-01-02 15:04:05",
					"2006-01-02",
					"2006/01/02 15:04:05",
					"2006/01/02",
					time.RFC1123,
					time.RFC822,
					time.RFC822Z,
				}

				var parsedTime time.Time
				var err error
				for _, format := range formats {
					parsedTime, err = time.Parse(format, v)
					if err == nil {
						break
					}
				}

				if err != nil {
					// 尝试解析时间戳
					if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
						parsedTime = time.Unix(timestamp, 0)
					} else if timestamp, err := strconv.ParseFloat(v, 64); err == nil {
						parsedTime = time.Unix(int64(timestamp), 0)
					} else {
						return fmt.Errorf("无法解析时间字符串: %s", v)
					}
				}
				field.Set(reflect.ValueOf(parsedTime))
			case float64:
				// Unix时间戳
				field.Set(reflect.ValueOf(time.Unix(int64(v), 0)))
			case int, int64:
				field.Set(reflect.ValueOf(time.Unix(reflect.ValueOf(v).Int(), 0)))
			case nil:
				// nil值保持零值
				return nil
			default:
				return fmt.Errorf("无法将 %T 转换为 time.Time", value)
			}
			return nil
		}

		// 特殊处理 sql.NullTime
		if fieldType == reflect.TypeOf(sql.NullTime{}) {
			nullTime := sql.NullTime{}

			switch v := value.(type) {
			case time.Time:
				nullTime.Time = v
				nullTime.Valid = true
			case string:
				if v == "" || v == "null" || v == "NULL" {
					// 无效的NullTime
					nullTime.Valid = false
				} else {
					// 尝试解析时间
					formats := []string{
						time.RFC3339,
						"2006-01-02 15:04:05",
						"2006-01-02",
					}

					var parsedTime time.Time
					var err error
					for _, format := range formats {
						parsedTime, err = time.Parse(format, v)
						if err == nil {
							break
						}
					}

					if err != nil {
						nullTime.Valid = false
					} else {
						nullTime.Time = parsedTime
						nullTime.Valid = true
					}
				}
			case nil:
				nullTime.Valid = false
			default:
				return fmt.Errorf("无法将 %T 转换为 sql.NullTime", value)
			}

			field.Set(reflect.ValueOf(nullTime))
			return nil
		}

		// 特殊处理 sql.NullString
		if fieldType == reflect.TypeOf(sql.NullString{}) {
			nullString := sql.NullString{}

			switch v := value.(type) {
			case string:
				nullString.String = v
				nullString.Valid = true
			case nil:
				nullString.Valid = false
			default:
				str := fmt.Sprintf("%v", v)
				if str == "null" || str == "NULL" {
					nullString.Valid = false
				} else {
					nullString.String = str
					nullString.Valid = true
				}
			}

			field.Set(reflect.ValueOf(nullString))
			return nil
		}

		// 特殊处理 sql.NullInt64
		if fieldType == reflect.TypeOf(sql.NullInt64{}) {
			nullInt := sql.NullInt64{}

			switch v := value.(type) {
			case int, int8, int16, int32, int64:
				nullInt.Int64 = reflect.ValueOf(v).Int()
				nullInt.Valid = true
			case string:
				if v == "" || v == "null" || v == "NULL" {
					nullInt.Valid = false
				} else {
					parsed, err := strconv.ParseInt(v, 10, 64)
					if err != nil {
						nullInt.Valid = false
					} else {
						nullInt.Int64 = parsed
						nullInt.Valid = true
					}
				}
			case nil:
				nullInt.Valid = false
			default:
				return fmt.Errorf("无法将 %T 转换为 sql.NullInt64", value)
			}

			field.Set(reflect.ValueOf(nullInt))
			return nil
		}

		// 其他结构体类型，递归处理
		if subMap, ok := value.(map[string]interface{}); ok {
			if field.Kind() == reflect.Ptr {
				// 指针类型需要分配内存
				if field.IsNil() {
					field.Set(reflect.New(fieldType.Elem()))
				}
				return fillStruct(field.Interface(), subMap)
			} else {
				return fillStruct(field.Addr().Interface(), subMap)
			}
		}

		// 尝试通过JSON转换
		jsonBytes, err := json.Marshal(value)
		if err == nil {
			temp := reflect.New(fieldType)
			if err := json.Unmarshal(jsonBytes, temp.Interface()); err == nil {
				field.Set(temp.Elem())
				return nil
			}
		}

		return fmt.Errorf("无法将 %T 转换为结构体 %v", value, fieldType)

	case reflect.Slice:
		// 处理切片
		if val.Kind() == reflect.Slice {
			sliceLen := val.Len()
			slice := reflect.MakeSlice(fieldType, sliceLen, sliceLen)

			for i := 0; i < sliceLen; i++ {
				elem := val.Index(i).Interface()
				err := setFieldValue(slice.Index(i), elem, fieldType.Elem())
				if err != nil {
					return err
				}
			}
			field.Set(slice)
			return nil
		}

		// 尝试将单个值转换为切片
		slice := reflect.MakeSlice(fieldType, 1, 1)
		if err := setFieldValue(slice.Index(0), value, fieldType.Elem()); err == nil {
			field.Set(slice)
			return nil
		}

		return fmt.Errorf("无法将 %T 转换为切片 %v", value, fieldType)

	case reflect.Map:
		// 处理map
		if val.Kind() == reflect.Map {
			mapType := fieldType
			keyType := mapType.Key()
			elemType := mapType.Elem()

			newMap := reflect.MakeMapWithSize(mapType, val.Len())

			iter := val.MapRange()
			for iter.Next() {
				mapKey := iter.Key()
				mapValue := iter.Value().Interface()

				// 转换key
				key := reflect.New(keyType).Elem()
				err := setFieldValue(key, mapKey.Interface(), keyType)
				if err != nil {
					return err
				}

				// 转换value
				value := reflect.New(elemType).Elem()
				err = setFieldValue(value, mapValue, elemType)
				if err != nil {
					return err
				}

				newMap.SetMapIndex(key, value)
			}
			field.Set(newMap)
			return nil
		}
		return fmt.Errorf("无法将 %T 转换为map", value)

	default:
		// 尝试通过JSON转换
		jsonBytes, err := json.Marshal(value)
		if err == nil {
			temp := reflect.New(fieldType)
			if err := json.Unmarshal(jsonBytes, temp.Interface()); err == nil {
				field.Set(temp.Elem())
				return nil
			}
		}

		return fmt.Errorf("不支持的字段类型: %v", fieldType.Kind())
	}

	return nil
}
