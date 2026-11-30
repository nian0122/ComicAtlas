package domain

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// ErrFilterInvalid 表示来源筛选位置、类型或值不符合声明。
var ErrFilterInvalid = errors.New("来源筛选条件无效")

// ValidateFilterChanges 校验变化的位置与值；类型是否与控件匹配由宿主按扩展类判断。
func ValidateFilterChanges(changes []FilterChange) error {
	if len(changes) > MaxFilterChanges {
		return fmt.Errorf("%w: 筛选条件过多", ErrFilterInvalid)
	}
	for _, change := range changes {
		if len(change.Positions) == 0 || len(change.Positions) > MaxFilterDepth {
			return fmt.Errorf("%w: 筛选位置无效", ErrFilterInvalid)
		}
		for _, position := range change.Positions {
			if position < 0 || position > MaxFilterIndex {
				return fmt.Errorf("%w: 筛选位置无效", ErrFilterInvalid)
			}
		}
		if err := validateFilterState(change.Value); err != nil {
			return err
		}
	}
	return nil
}

func validateFilterState(state FilterState) error {
	fields := 0
	if state.Select != nil {
		fields++
		if *state.Select < 0 || *state.Select > MaxFilterIndex {
			return fmt.Errorf("%w: 下拉筛选值无效", ErrFilterInvalid)
		}
	}
	if state.Text != nil {
		fields++
		if utf8.RuneCountInString(*state.Text) > MaxFilterText {
			return fmt.Errorf("%w: 文本筛选过长", ErrFilterInvalid)
		}
	}
	if state.CheckBox != nil {
		fields++
	}
	if state.TriState != nil {
		fields++
		if *state.TriState < 0 || *state.TriState > 2 {
			return fmt.Errorf("%w: 三态筛选值无效", ErrFilterInvalid)
		}
	}
	if state.Sort != nil {
		fields++
		if state.Sort.Index < 0 || state.Sort.Index > MaxFilterIndex {
			return fmt.Errorf("%w: 排序筛选值无效", ErrFilterInvalid)
		}
	}
	if fields != 1 {
		return fmt.Errorf("%w: 筛选值必须且只能指定一个字段", ErrFilterInvalid)
	}
	return nil
}
