import asyncio
import nats
import logging
import ast
import json
from datetime import datetime

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S'
)
logger = logging.getLogger(__name__)

class HMPSSubscriber:
    def __init__(self):
        self.nc = None
        self.subscription = None
        
    async def connect(self):
        try:
            self.nc = await nats.connect(
                "nats://localhost:4222",
                reconnect_time_wait=2,
                max_reconnect_attempts=-1,
                name="hmps-subscriber"
            )
            logger.info("Connected to NATS server")
        except Exception as e:
            logger.error(f"Failed to connect to NATS: {e}")
            
    async def subscribe(self):
        try:
            self.subscription = await self.nc.subscribe(
                "HMPS.>",  # Subscribe to all HMPS topics
                cb=self.message_handler
            )
            logger.info("Subscribed to HMPS topics")
        except Exception as e:
            logger.error(f"Failed to subscribe: {e}")
            
    async def message_handler(self, msg):
        try:
            subject = msg.subject
            data = msg.data.decode()
            
            # Parse the metadata string into a dictionary
            try:
                metadata = json.loads(data)  # Use json.loads instead of ast.literal_eval
                
                # Format timestamp
                timestamp = datetime.fromtimestamp(metadata['timestamp']).strftime('%Y-%m-%d %H:%M:%S')
                
                # Log the formatted message
                logger.info(
                    f"Topic: {subject}\n"
                    f"Value: {metadata['value']}\n"
                    f"Type: {metadata['type']}\n"
                    f"Description: {metadata['description']}\n"
                    f"Timestamp: {timestamp}\n"
                    f"{'-'*50}"
                )
            except json.JSONDecodeError as e:
                logger.error(f"Error parsing JSON metadata: {e}")
                logger.error(f"Raw data: {data}")
            except Exception as e:
                logger.error(f"Error processing metadata: {e}")
                logger.error(f"Raw data: {data}")
                
        except Exception as e:
            logger.error(f"Error handling message: {e}")
            
    async def run(self):
        await self.connect()
        await self.subscribe()
        
        try:
            while True:
                await asyncio.sleep(1)
        except Exception as e:
            logger.error(f"Error in main loop: {e}")
        finally:
            if self.subscription:
                await self.subscription.unsubscribe()
            if self.nc:
                await self.nc.close()

async def main():
    subscriber = HMPSSubscriber()
    await subscriber.run()

if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        logger.info("Shutting down...") 