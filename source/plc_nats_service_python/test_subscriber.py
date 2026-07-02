import asyncio
import nats
import logging
import json
from typing import Dict, Union
from datetime import datetime

logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S'
)
logger = logging.getLogger(__name__)

class TagMonitor:
    def __init__(self):
        self.tag_values: Dict[str, Dict] = {}  # Changed to store full metadata
    
    async def message_handler(self, msg):
        try:
            subject = msg.subject
            data = msg.data.decode()
            
            # Parse the metadata string into a dictionary
            try:
                metadata = json.loads(data)
                self.tag_values[subject] = metadata
                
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
    
    def get_tag_value(self, tag_name: str) -> Union[float, bool, None]:
        """Get the latest value for a specific tag"""
        metadata = self.tag_values.get(tag_name)
        if metadata:
            try:
                value = metadata['value']
                tag_type = metadata['type'].upper()
                
                if 'BOOL' in tag_type:
                    return value.lower() == 'true'
                elif any(t in tag_type for t in ['DINT', 'INT', 'SINT', 'REAL']):
                    return float(value)
                return value
            except (ValueError, KeyError):
                return None
        return None
    
    def get_tag_metadata(self, tag_name: str) -> Dict:
        """Get the full metadata for a specific tag"""
        return self.tag_values.get(tag_name, {})

async def main():
    monitor = TagMonitor()
    nc = await nats.connect("nats://localhost:4222")
    
    # Subscribe to all KS_Line messages
    await nc.subscribe("KS_Line.>", cb=monitor.message_handler)
    logger.info("Listening for messages...")
    
    while True:
        # Example: Periodically check specific tag values with metadata
        cv31028_metadata = monitor.get_tag_metadata('KS_Line.CV31028_PIDE.PV')
        if cv31028_metadata:
            timestamp = datetime.fromtimestamp(cv31028_metadata['timestamp']).strftime('%Y-%m-%d %H:%M:%S')
            logger.info(
                f"CV31028 Current Value: {cv31028_metadata['value']}\n"
                f"Description: {cv31028_metadata['description']}\n"
                f"Last Updated: {timestamp}"
            )
        
        # Example: Check boolean tag values
        limit_outfeed_right = monitor.get_tag_value('KS_Line.CNVR31007_Limit_Outfeed_Right')
        if limit_outfeed_right is not None:
            logger.info(f"Limit Outfeed Right: {limit_outfeed_right}")
        
        await asyncio.sleep(5)  # Check every 5 seconds

if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        logger.info("Shutting down...")
