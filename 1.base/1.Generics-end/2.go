package cache
import "cmp"
type Cache[K cmp.Ordered, V any] struct {
    data map[K]V
}
func New[K cmp.Ordered, V any]() *Cache[K, V]{
	return &Cache[K, V]{
		data: make(map[K]V),
	}
}
func (c *Cache[K, V])Set(k K, v V){
	c.data[k] = v
}
func (c *Cache[K, V])Get(k K) (V, bool){
	v, ok := c.data[k]
	return v, ok
}
func (c *Cache[K, V])Delete(k K){
	delete(c.data, k)
}