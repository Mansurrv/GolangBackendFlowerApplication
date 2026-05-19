#!/usr/bin/env python3
import asyncio
from nats.aio.client import Client as NATS

async def main():
    nc = NATS()
    await nc.connect("nats://nats:4222")
    payload = '{"orderId":"test-order-1","userId":"test-user-1","floristId":"fl-1","deliverId":"","status":"created","totalPrice":9.99,"city":"TestCity","createdAt":"2026-05-19T02:17:00Z"}'
    await nc.publish("flowerapp.order.created", payload.encode())
    await nc.flush()
    await nc.close()
    print("published")

if __name__ == '__main__':
    asyncio.run(main())
