package tool

// TransformMap transforms map of type IN into a map of type OUT.
// The main point of this function is to optimize memory usage. It allocates a single slice for
// the elements in values of the map rather than a slice per key.
func TransformMap[K comparable, E, V1, V2 any, IN ~map[K]V1, OUT ~map[K]V2](
	in IN,
	v1Len func(V1) int,
	appendV1ToSlice func(V1, []E) []E,
	elemToV2 func([]E) V2,
) OUT {

	if len(in) == 0 {
		return nil
	}

	result := make(OUT, len(in))
	valsLen := 0
	for _, v := range in {
		valsLen += v1Len(v)
	}
	vals := make([]E, 0, valsLen) // allocate backing array for all elements in one go
	for k, v := range in {
		vals = appendV1ToSlice(v, vals)
		// set capacity to length to protect against potential append overwriting next value
		lk := len(vals)
		result[k] = elemToV2(vals[:lk:lk])
		vals = vals[lk:]
	}
	return result
}

func SliceToMap[K comparable, E, V1, V2 any, IN ~[]V1, OUT ~map[K]V2](
	in IN,
	v1Len func(V1) int,
	appendV1ToSlice func(V1, []E) []E,
	elemToV2 func(V1, []E) (K, V2),
) OUT {

	if len(in) == 0 {
		return nil
	}

	result := make(OUT, len(in))
	valsLen := 0
	for _, v := range in {
		valsLen += v1Len(v)
	}
	vals := make([]E, 0, valsLen) // allocate backing array for all elements in one go
	for _, v1 := range in {
		vals = appendV1ToSlice(v1, vals)
		// set capacity to length to protect against potential append overwriting next value
		lk := len(vals)
		key, v2 := elemToV2(v1, vals[:lk:lk])
		result[key] = v2
		vals = vals[lk:]
	}
	return result
}

func MapToSlice[K comparable, E, V1, V2 any, IN ~map[K]V1, OUT ~[]V2](
	in IN,
	v1Len func(V1) int,
	appendV1ToSlice func(V1, []E) []E,
	elemToV2 func(K, []E) V2,
) OUT {

	if len(in) == 0 {
		return nil
	}

	result := make(OUT, 0, len(in))
	valsLen := 0
	for _, v := range in {
		valsLen += v1Len(v)
	}
	vals := make([]E, 0, valsLen) // allocate backing array for all elements in one go
	for k, v1 := range in {
		vals = appendV1ToSlice(v1, vals)
		// set capacity to length to protect against potential append overwriting next value
		lk := len(vals)
		result = append(result, elemToV2(k, vals[:lk:lk]))
		vals = vals[lk:]
	}
	return result
}
