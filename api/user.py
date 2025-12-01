from fastapi import APIRouter, Depends, HTTPException
from schemas.users import UserCreate
from core.config import get_db, SessionLocal
from models import users


router = APIRouter()

@router.post("/user")
def create_user(user_data: UserCreate, db: SessionLocal = Depends(get_db)):
    
    existing_user = db.query(users.User).filter(users.User == user_data.email).first()
    if existing_user:
        raise HTTPException( status_code=400, detail="El usuario ya existe." )
    
    new_user = users.User(
        id = user_data.id,
        email = user_data.email,
        password = user_data.password
    )

    db.add(new_user)
    db.commit()
    db.refresh(new_user)

    return new_user