package main

import "fmt"

type routingTable map[int]int

var allRoutes []routingTable

var ret int

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {

	ret = -1

	for i := 0; i < n; i++ {
		allRoutes = append(allRoutes, make(routingTable))
	}

	for i := 0; i < len(flights); i++ {
		flight := flights[i]
		route := allRoutes[flight[0]]
		route[flight[1]] = flight[2]
	}

	depthK(0, 0, src, dst, k)

	return ret
}

func depthK(n int, cost int, src int, dst int, k int) {
	for key, val := range allRoutes[src] {
		if n == k {
			if dst == key {
				if ret == -1 {
					ret = val + cost
				} else if ret > cost+val {
					ret = cost + val
				}
			}
		} else {
			depthK(n+1, cost+val, key, dst, k)
		}
	}
}

func findCheapestPrice1(n int, flights [][]int, src int, dst int, k int) int {
	price := make([]int, n)
	for i := 0; i < n; i++ {
		price[i] = -1
	}

	price[src] = 0

	for stop := 0; stop <= k; stop++ {
		temp := make([]int, n)
		copy(temp, price)

		for _, flight := range flights {
			from := flight[0]
			to := flight[1]
			p := flight[2]

			if price[from] == -1 {
				continue
			}

			total := price[from] + p

			if temp[to] == -1 || temp[to] > total {
				temp[to] = total
			}
		}

		price = temp
	}

	return price[dst]
}

func main() {
	flights := [][]int{{4, 1, 1}, {1, 2, 3}, {0, 3, 2}, {0, 4, 10}, {3, 1, 1}, {1, 4, 3}}
	src := 2
	dst := 1
	k := 1
	fmt.Println(findCheapestPrice(5, flights, src, dst, k))
	fmt.Println(findCheapestPrice1(5, flights, src, dst, k))
}
