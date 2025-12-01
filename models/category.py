from sqlalchemy import String, Integer, Column, ForeignKey
from core.config import  Base

class Category(Base): 
    __tablename__ = "category"

    id = Column(Integer, primary_key=True, index=True)
    id_sub = Column(String(36), ForeignKey("users.id", ondelete="CASCADE"), nullable=True, index=True)
    color = Column(String, nullable=True)
    name = Column(String, nullable=True)
    max_amount = Column(Integer, nullable=True)