#!/usr/bin/env python3
import asyncio
from nats.aio.client import Client as NATS

async def main():
    nc = NATS()
    await nc.connect("nats://nats:4222")
    # Try JetStream manager
    try:
        jsm = nc.jetstream_manager()
        print('got jsm')
        try:
            await jsm.add_stream(name='FLOWERAPP_EVENTS', subjects=['flowerapp.*'], storage='file', max_age=604800)
            print('added stream')
        except Exception as e:
            print('add_stream error:', e)
        try:
            await jsm.get_key_value('FLOWERAPP_DEDUP')
            print('kv exists')
        except Exception as e:
            print('kv missing, creating:', e)
            try:
                await jsm.create_key_value('FLOWERAPP_DEDUP', ttl=86400)
                print('created kv')
            except Exception as e2:
                print('create kv error:', e2)
    except Exception as e:
        print('jetstream_manager error:', e)
    finally:
        await nc.close()

if __name__ == '__main__':
    asyncio.run(main())
