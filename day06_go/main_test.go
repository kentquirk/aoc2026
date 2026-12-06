package main

import "testing"

func TestFindEdgeNode1(t *testing.T) {
	// create a simple grid with 4 nodes in a line
	n1 := &node{value: 1}
	n2 := &node{value: 2}
	n3 := &node{value: 3}
	n4 := &node{value: 4}
	n1.connections = []*node{n2}
	n2.connections = []*node{n1, n3}
	n3.connections = []*node{n2, n4}
	n4.connections = []*node{n3}

	// test findEdgeNode starting from n2, ignoring n1
	edge := findEdgeNode(n2, n1)
	if edge != n3 {
		t.Errorf("Expected edge node to be n3, got %v", edge)
	}

	// test findEdgeNode starting from n3, ignoring n4
	edge = findEdgeNode(n3, n4)
	if edge != n2 {
		t.Errorf("Expected edge node to be n2, got %v", edge)
	}
}

func TestFindEdgeNode2(t *testing.T) {
	// create a grid with 9 nodes in a 3x3 square
	n1 := &node{value: 1}
	n2 := &node{value: 2}
	n3 := &node{value: 3}
	n4 := &node{value: 4}
	n5 := &node{value: 5}
	n6 := &node{value: 6}
	n7 := &node{value: 7}
	n8 := &node{value: 8}
	n9 := &node{value: 9}

	n1.connections = []*node{n2, n4}
	n2.connections = []*node{n1, n3, n5}
	n3.connections = []*node{n2, n6}
	n4.connections = []*node{n1, n5, n7}
	n5.connections = []*node{n2, n4, n6, n8}
	n6.connections = []*node{n3, n5, n9}
	n7.connections = []*node{n4, n8}
	n8.connections = []*node{n5, n7, n9}
	n9.connections = []*node{n6, n8}

	// test findEdgeNode starting from n1, ignoring nil; it should either
	// return n2 and n3 or n4 and n7, and then we can start again from n1 and pass
	// in the previous result as the ignore node.
	edge1 := findEdgeNode(n1, nil)
	if edge1 != n2 && edge1 != n4 {
		t.Errorf("Expected edge node to be n2 or n4, got %v", edge1)
	}
	var expectedEdge *node
	var nextCorner *node
	switch edge1 {
	case n2:
		expectedCorner := n3
		nextCorner = n7
		expectedEdge = n4
		corner1 := findEdgeNode(edge1, n1)
		if corner1 != expectedCorner {
			t.Errorf("Expected corner node to be %v, got %v", expectedCorner, corner1)
		}
	case n4:
		expectedCorner := n7
		nextCorner = n3
		corner1 := findEdgeNode(edge1, n1)
		if corner1 != expectedCorner {
			t.Errorf("Expected corner node to be %v, got %v", expectedCorner, corner1)
		}
	}
	edge2 := findEdgeNode(n1, edge1)
	if edge2 != expectedEdge {
		t.Errorf("Expected edge node to be %v, got %v", expectedEdge, edge2)
	}
	corner2 := findEdgeNode(edge2, n1)
	if corner2 != nextCorner {
		t.Errorf("Expected corner node to be %v, got %v", nextCorner, corner2)
	}
}

func TestRotation90(t *testing.T) {
	// create a 5x5 grid numbered 1 to 25, then rotate it 4 times and check that it's back to the original orientation
	grid := &grid{nodes: make(map[int]*node)}
	grid.center = 13
	for i := 1; i <= 25; i++ {
		grid.nodes[i] = &node{value: i, coord: &coord{x: (i - 1) % 5, y: (i - 1) / 5}}
	}
	grid.moveCenterToOrigin()
	grid.Print()

	originalCoords := make(map[int]coord)
	for i, n := range grid.nodes {
		originalCoords[i] = *n.coord
	}
	for i := 0; i < 4; i++ {
		grid.moveTo(1, coord{11, 3})
		grid.rotate90()
	}
	for i, n := range grid.nodes {
		if *n.coord != originalCoords[i] {
			t.Errorf("Expected node %d to have coord %v, got %v", i, originalCoords[i], *n.coord)
		}
	}
}

func TestMoveTo(t *testing.T) {
	// create a 5x5 grid numbered 1 to 25, then move it, moveCenterToOrigin and check that it's back to the original orientation
	grid := &grid{nodes: make(map[int]*node)}
	grid.center = 13
	for i := 1; i <= 25; i++ {
		grid.nodes[i] = &node{value: i, coord: &coord{x: (i - 1) % 5, y: (i - 1) / 5}}
	}
	grid.moveCenterToOrigin()

	originalCoords := make(map[int]coord)
	for i, n := range grid.nodes {
		originalCoords[i] = *n.coord
	}
	grid.moveTo(1, coord{11, 3})
	grid.moveCenterToOrigin()
	for i, n := range grid.nodes {
		if *n.coord != originalCoords[i] {
			t.Errorf("Expected node %d to have coord %v, got %v", i, originalCoords[i], *n.coord)
		}
	}
}
