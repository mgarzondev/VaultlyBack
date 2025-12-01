from sqlalchemy import Column, String, DateTime, func
from core.config import Base

class User(Base):
    __tablename__ = "users"

    id = Column(String(37), primary_key=True, index=True)
    email = Column(String)
    password = Column(String)
    created_at = Column(DateTime(timezone=True), server_default=func.now())

