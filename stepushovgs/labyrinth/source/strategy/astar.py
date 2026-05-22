from source.strategy import PathFindingStrategy
from source.classes import Maze, Cell


class AStar(PathFindingStrategy):
    @property
    def name(self) -> str:
        return "A*"
    
    def findPath(self, maze: Maze, start: Cell, exit: Cell):
        pass

    def __A__(self, maze: Maze, start: Cell, exit: Cell): 
        pass