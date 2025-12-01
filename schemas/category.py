from pydantic import BaseModel
from enum import Enum

class CategoryColors(str, Enum):
    red = "red"
    blue = "blue"
    brown = "brown"
    green = "green"
    purple = "purple"
    orange = "orange"
    black = "black"
    creme = "creme"

class CreateCategory(BaseModel):
    color = CategoryColors
    name = str
    max_amount = int 