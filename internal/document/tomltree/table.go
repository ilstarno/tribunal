// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tomltree

type Table map[string]any

func (t Table) Table(key string) (Table, error) {
	value, present := t[key]
	if !present {
		return nil, nil
	}
	child, ok := value.(map[string]any)
	if !ok {
		return nil, ErrDocument
	}
	return Table(child), nil
}

func (t Table) StringCount(key string) (int, error) {
	value, present := t[key]
	if !present {
		return 0, nil
	}
	items, ok := value.([]any)
	if !ok {
		return 0, ErrDocument
	}
	for _, item := range items {
		if _, ok := item.(string); !ok {
			return 0, ErrDocument
		}
	}
	return len(items), nil
}
