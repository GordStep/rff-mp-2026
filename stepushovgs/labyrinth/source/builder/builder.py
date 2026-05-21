from abc import ABC, abstractmethod


from source.classes.maze import Maze

class MazeBuilder(ABC):
    @abstractmethod
    def buildFromFile(self, filename: str) -> Maze:
        pass