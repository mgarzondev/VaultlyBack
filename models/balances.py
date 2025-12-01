from sqlalchemy import Column, String, Integer, ForeignKey
from core.config import Base

class Balances(Base): 
    __tablename__ = "balances"

    id = Column(Integer, primary_key=True, index=True)
    id_sub = Column(String(36), ForeignKey("users.id", ondelete="CASCADE"), index=True, nullable=True)
    total_income = Column(Integer, default=0)
    total_expense = Column(Integer, default=0)