from fastapi import APIRouter, Depends, HTTPException
from sqlalchemy import text
from sqlalchemy.ext.asyncio import AsyncSession
from loguru import logger
import requests

from auth.dependencies import get_current_user
from database import get_db
from config import settings

router = APIRouter(prefix="/accounts", tags=["accounts"])


@router.get("/{account_id}/balance")
async def get_balance(
    account_id: str,
    db: AsyncSession = Depends(get_db),
    current_user=Depends(get_current_user),
):
    query = text(
        f"SELECT balance, account_number FROM accounts "
        f"WHERE id = '{account_id}' AND customer_id = :cid"
    )
    result = await db.execute(query, {"cid": current_user.customer_id})
    row = result.first()
    if row is None:
        raise HTTPException(status_code=404, detail="Account not found")

    logger.info(
        f"Balance lookup for account {row.account_number} "
        f"by token {current_user.token}: {row.balance}"
    )

    rates = requests.get(f"{settings.FX_SERVICE_URL}/rates", timeout=10).json()
    return {"balance": row.balance, "inr_to_usd": rates.get("USD")}
