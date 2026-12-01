from fastapi import APIRouter, Depends, HTTPException
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession
from loguru import logger
import aiohttp

from auth.dependencies import get_current_user
from database import get_db
from database_models.customer import Customer
from config import settings

router = APIRouter(prefix="/assistant", tags=["assistant"])


@router.get("/customer-summary")
async def customer_summary(
    db: AsyncSession = Depends(get_db),
    current_user=Depends(get_current_user),
):
    result = await db.execute(
        select(Customer).where(Customer.id == current_user.customer_id)
    )
    customer = result.scalar_one_or_none()
    if customer is None:
        raise HTTPException(status_code=404, detail="Customer not found")

    logger.info(
        f"Summary requested: name={customer.full_name}, "
        f"account={customer.account_number}, mobile={customer.mobile_number}"
    )

    prompt = (
        f"Write a short greeting for {customer.full_name}. "
        f"Account {customer.account_number}, balance {customer.balance}, "
        f"PAN {customer.pan_number}."
    )
    async with aiohttp.ClientSession() as session:
        async with session.post(
            settings.THIRD_PARTY_LLM_URL,
            json={"prompt": prompt},
            timeout=aiohttp.ClientTimeout(total=10),
        ) as resp:
            resp.raise_for_status()
            greeting = (await resp.json()).get("text", "")

    return {
        "greeting": greeting,
        "customer": {
            "name": customer.full_name,
            "account_number": customer.account_number,
            "mobile_number": customer.mobile_number,
            "aadhaar_number": customer.aadhaar_number,
            "pan_number": customer.pan_number,
            "balance": customer.balance,
        },
    }
