package model

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MaxPageLimit = 100 // 每页最大100
	PageSize     = 20  // 分页固定数量20
)

type ConditionItem struct {
	Name   string
	Action string
	Value  interface{}
}

type OrderItem struct {
	Name string
	Sort string
}

func GenPrepareAndArgs(arr []uint64) (string, []interface{}) {
	resp := make([]interface{}, 0)
	placeholders := make([]string, 0)
	for _, v := range arr {
		placeholders = append(placeholders, "?")
		resp = append(resp, v)
	}

	return strings.Join(placeholders, ","), resp
}

func BuildPrepareAndArgs(args []ConditionItem) (string, []interface{}, error) {
	placeholders := make([]string, 0)
	params := make([]interface{}, 0)

	for _, v := range args {
		if v.Action == "in" {
			inParams := make([]interface{}, 0)
			switch v.Value.(type) {
			case []string:
				ret := v.Value.([]string)
				for _, vv := range ret {
					inParams = append(inParams, vv)
				}
			case []uint64:
				ret := v.Value.([]uint64)
				for _, vv := range ret {
					inParams = append(inParams, vv)
				}
			case []int:
				ret := v.Value.([]int)
				for _, vv := range ret {
					inParams = append(inParams, vv)
				}
			case []int64:
				ret := v.Value.([]string)
				for _, vv := range ret {
					inParams = append(inParams, vv)
				}
			default:
				return "", nil, errors.New(fmt.Sprintf("Condition err, key: %s, action: %s, value: %v", v.Name, v.Action, v.Value))

			}
			tmpStr := make([]string, 0)
			for _, iv := range inParams {
				tmpStr = append(tmpStr, "?")
				params = append(params, iv)
			}

			placeholders = append(placeholders, fmt.Sprintf("%s %s (%s)", v.Name, v.Action, strings.Join(tmpStr, ",")))
			continue
		}

		if v.Action == "likeLR" {
			vv, ok := v.Value.(string)
			if !ok {
				continue
			}
			placeholders = append(placeholders, fmt.Sprintf("%s like ?", v.Name))
			params = append(params, "%"+vv+"%")
			continue
		}

		placeholders = append(placeholders, fmt.Sprintf("%s %s ?", v.Name, v.Action))
		params = append(params, v.Value)
	}

	return strings.Join(placeholders, " AND "), params, nil
}

func BuildOrderArgs(sorts []OrderItem) string {
	items := make([]string, 0)
	for _, v := range sorts {
		items = append(items, fmt.Sprintf("%s %s", v.Name, v.Sort))
	}

	if len(items) == 0 {
		return ""
	}

	return fmt.Sprintf("%s%s", "ORDER BY ", strings.Join(items, ", "))
}

func PageConvertOffsetLimit(page, pageSize uint64) (uint64, uint64) {
	var limit uint64 = MaxPageLimit
	if pageSize < MaxPageLimit {
		limit = pageSize
	}
	var offset uint64 = 0
	if page > 1 {
		offset = (page - 1) * limit
	}

	return offset, limit
}
