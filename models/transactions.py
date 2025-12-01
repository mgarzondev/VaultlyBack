from sqlalchemy import Column, String, Integer, ForeignKey, DateTime, func
from core.config import Base

class Transactions(Base):
    __tablename__ = "transactions"

    id = Column(Integer, primary_key=True, index=True)
    id_sub = Column(String(36), ForeignKey("users.id", ondelete="CASCADE"), nullable=False, index=True)
    id_category = Column(Integer, ForeignKey("category.id", ondelete="CASCADE"), nullable=False, index=True)
    amount = Column(Integer, nullable=False)
    type = Column(String, nullable=False)
    description = Column(String(50))
    created_at = Column(DateTime(timezone=True), server_default=func.now())

    