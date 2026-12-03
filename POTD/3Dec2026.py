class Solution(object):
    def _topoSort(self, graph, inDegree):
        count = len(graph)
        q = deque(i for i in range(count) if inDegree[i] == 0)
        order = []

        while q:
            curr = q.popleft()
            order.append(curr)
            for neighbor in graph[curr]:
                inDegree[neighbor] -= 1
                if inDegree[neighbor] == 0:
                    q.append(neighbor)

        return order if len(order) == count else []

    def sortItems(self, n, m, group, beforeItems):
        """
        :type n: int
        :type m: int
        :type group: List[int]
        :type beforeItems: List[List[int]]
        :rtype: List[int]
        """
        groupCount = m
        for i in range(n):
            if group[i] == -1:
                group[i] = groupCount
                groupCount += 1

        itemGraph = [[] for _ in range(n)]
        groupGraph = [[] for _ in range(groupCount)]
        itemInDegree = [0] * n
        groupInDegree = [0] * groupCount

        for i in range(n):
            toGroup = group[i]
            for prev in beforeItems[i]:
                itemGraph[prev].append(i)
                itemInDegree[i] += 1

                fromGroup = group[prev]
                if fromGroup != toGroup:
                    groupGraph[fromGroup].append(toGroup)
                    groupInDegree[toGroup] += 1

        groupOrder = self._topoSort(groupGraph, groupInDegree)
        itemOrder = self._topoSort(itemGraph, itemInDegree)

        if not groupOrder or not itemOrder:
            return []

        groupedItems = [[] for _ in range(groupCount)]
        for item in itemOrder:
            groupedItems[group[item]].append(item)

        ans = []
        for g in groupOrder:
            ans.extend(groupedItems[g])

        return ans
