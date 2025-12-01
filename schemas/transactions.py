from pydantic import BaseModel
from enum import Enum

class TransactionType(str, Enum):
    income = "income"
    expense = "expense"

class CreateTransaction(BaseModel):
    category_id: int 
    amount: int 
    type: TransactionType
    description: str | None = None