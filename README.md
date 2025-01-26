# Lem-in

Lem-in is a pathfinding program designed to calculate the most efficient way for ants to travel from a starting room to an ending room through a network of interconnected rooms. The primary goal is to find multiple non-overlapping paths and distribute the ants in a way that minimizes the total number of turns.

## Features
- **Pathfinding:** Finds all possible paths from start to end.
- **Optimization:** Selects the optimal combination of paths to minimize the number of turns.
- **Ant Distribution:** Balances ants across paths efficiently.

## How It Works
1. **Input:** Lem-in parses a map of rooms and connections from the input. Each room can connect to multiple others.
2. **Find Paths:** It uses depth-first search (DFS) to find all potential paths from start to end.
3. **Optimize Paths:** It sorts paths by length and evaluates combinations to find the most efficient setup.
4. **Simulate Movement:** Ants are distributed across the selected paths, ensuring minimal turns.

## Key Functions
- `findAllPaths`: Uses DFS to discover all paths from start to end.
- `findPaths`: Evaluates and selects the best set of paths using recursion and backtracking.

## Usage
1. Compile the program.
2. Run it with a map file as input.
3. The program outputs the optimal path distribution and ant movements.

## Example
Input:
```
3
##start
A
B
##end
C
A-B
B-C
```
Output:
```
Ant 1: A -> B -> C
Ant 2: A -> B -> C
Ant 3: A -> B -> C
```

