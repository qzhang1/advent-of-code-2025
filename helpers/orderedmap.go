package helpers

import "container/list"

type KeyValuePair[K comparable, V any] struct {
	Key   K
	Value V
}

type OrderedMap[K comparable, V any] struct {
	items map[K]*list.Element
	list  *list.List
}

func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{
		items: map[K]*list.Element{},
		list:  list.New(),
	}
}

func (om *OrderedMap[K, V]) Put(key K, value V) {
	if elem, exists := om.items[key]; exists {
		elem.Value = KeyValuePair[K, V]{Key: key, Value: value}
	} else {
		elem := om.list.PushBack(KeyValuePair[K, V]{Key: key, Value: value})
		om.items[key] = elem
	}
}

func (om *OrderedMap[K, V]) Get(key K) (V, bool) {
	if elem, exists := om.items[key]; exists {
		kv := elem.Value.(KeyValuePair[K, V])
		return kv.Value, true
	}
	var zero V
	return zero, false
}

func (om *OrderedMap[K, V]) Delete(key K) {
	if elem, exists := om.items[key]; exists {
		om.list.Remove(elem)
		delete(om.items, key)
	}
}

func (om *OrderedMap[K, V]) Keys() []K {
	keys := make([]K, 0, om.list.Len())
	for e := om.list.Front(); e != nil; e = e.Next() {
		kv := e.Value.(KeyValuePair[K, V])
		keys = append(keys, kv.Key)
	}
	return keys
}

func (om *OrderedMap[K, V]) Values() []V {
	values := make([]V, 0, om.list.Len())
	for e := om.list.Front(); e != nil; e = e.Next() {
		kv := e.Value.(KeyValuePair[K, V])
		values = append(values, kv.Value)
	}
	return values
}
