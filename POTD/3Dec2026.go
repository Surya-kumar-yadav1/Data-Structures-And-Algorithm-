func topoSort(graph [][]int, inDegree []int) []int {
	count := len(graph)
	queue := make([]int, 0, count)
	order := make([]int, 0, count)

	for i := 0; i < count; i++ {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	for head := 0; head < len(queue); head++ {
		curr := queue[head]
		order = append(order, curr)
		for _, neighbor := range graph[curr] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(order) == count {
		return order
	}
	return nil
}

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	groupCount := m
	for i := 0; i < n; i++ {
		if group[i] == -1 {
			group[i] = groupCount
			groupCount++
		}
	}

	itemGraph := make([][]int, n)
	groupGraph := make([][]int, groupCount)
	itemInDegree := make([]int, n)
	groupInDegree := make([]int, groupCount)

	for i := 0; i < n; i++ {
		toGroup := group[i]
		for _, prev := range beforeItems[i] {
			itemGraph[prev] = append(itemGraph[prev], i)
			itemInDegree[i]++

			fromGroup := group[prev]
			if fromGroup != toGroup {
				groupGraph[fromGroup] = append(groupGraph[fromGroup], toGroup)
				groupInDegree[toGroup]++
			}
		}
	}

	groupOrder := topoSort(groupGraph, groupInDegree)
	itemOrder := topoSort(itemGraph, itemInDegree)

	if groupOrder == nil || itemOrder == nil {
		return []int{}
	}

	groupedItems := make([][]int, groupCount)
	for _, item := range itemOrder {
		groupedItems[group[item]] = append(groupedItems[group[item]], item)
	}

	ans := make([]int, 0, n)
	for _, g := range groupOrder {
		ans = append(ans, groupedItems[g]...)
	}

	return ans
}
