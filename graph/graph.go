
package graph

type Graph struct {
    Adj map[int][]int
}

func New() *Graph {
    return &Graph{Adj: make(map[int][]int)}
}

func (g *Graph) AddEdge(u, v int) {
    g.Adj[u] = append(g.Adj[u], v)
}

func (g *Graph) BFS(start int) []int {
    q := []int{start}
    visited := map[int]bool{start: true}
    res := []int{}
    for len(q) > 0 {
        node := q[0]; q = q[1:]
        res = append(res, node)
        for _, nb := range g.Adj[node] {
            if !visited[nb] {
                visited[nb] = true
                q = append(q, nb)
            }
        }
    }
    return res
}
