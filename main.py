from fastapi import FastAPI
from api import transaction, user, category, balance

app = FastAPI()

app.include_router(user.router)