func Contains[T comparable](slice []T, item T) bool{
	for _, x := range slice {
		if x == item {
			return true
		}
	}
	return false
}
import "cmp"

func Max[T cmp.Ordered](a, b T) T {
    if a > b {
        return a
    }
    return b
}
