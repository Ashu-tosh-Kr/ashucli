package shared

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"
)

type item struct {
	val string
}

func (i item) Title() string {
	if len(strings.Split(i.val, "/")) > 1 {
		return strings.Split(i.val, "/")[1]
	} else {
		return i.val
	}
}
func (i item) Description() string {
	if len(strings.Split(i.val, "/")) > 1 {
		return i.val
	} else {
		return ""
	}
}

func (i item) FilterValue() string {
	return i.val
}

func MakeItems(slice []string) []list.Item {
	values := []list.Item{}
	for _, val := range slice {
		values = append(values, item{val: val})
	}
	return values
}
