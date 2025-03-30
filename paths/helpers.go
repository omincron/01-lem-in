package paths

import "sort"

// sortRoutes sorts the provided slice of routes in ascending order based on the length of each route.
// The sorting ensures that shorter paths come first, which can be useful for optimizing or processing the paths.
func sortRoutes(allRoutes [][]string) {
	sort.Slice(allRoutes, func(i int, j int) bool {
		return len(allRoutes[i]) < len(allRoutes[j])
	})
}
