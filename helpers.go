package main

func remove[T any](array []T, idx int) []T {
	array[idx] = array[len(array)-1]
	array = array[:len(array)-1]
	return array
}
