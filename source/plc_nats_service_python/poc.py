# Save this as poc.py
import asyncio
import csv
import nats
from pycomm3 import LogixDriver
from dataclasses import dataclass
from typing import Dict, List
import logging
from logging.handlers import RotatingFileHandler
import time
import os
import json

# Create logs directory if it doesn't exist
os.makedirs('logs', exist_ok=True)

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(levelname)s - %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S',
    handlers=[
        RotatingFileHandler(
            'logs/poc.log',
            maxBytes=10*1024*1024,  # 10MB
            backupCount=5,
            encoding='utf-8'
        )
    ]
)
logger = logging.getLogger(__name__)

# Only log errors from other libraries
logging.getLogger('asyncio').setLevel(logging.ERROR)
logging.getLogger('nats').setLevel(logging.ERROR)

@dataclass
class PLCTag:
    topic_name: str
    ip_address: str
    tag_name: str
    update_rate: float
    description: str = ""  # Make description optional with default empty string

class PLCReader:
    def __init__(self, ip_address: str, csv_path: str = "config/plc_config.csv"):
        self.ip_address = ip_address
        self.retry_delay = 10  # seconds between retries
        self.tags = self._load_tags(csv_path)
        self.plc = LogixDriver(
            self.ip_address,
            init_tags=True,
            large_forward_open=True
        )
        self.connect()
    
    def _load_tags(self, csv_path: str) -> list:
        """Load tags from CSV file."""
        try:
            with open(csv_path, 'r') as f:
                reader = csv.DictReader(f)
                return [row for row in reader if row['ip_address'] == self.ip_address]
        except Exception as e:
            logger.error(f"Error loading tags from {csv_path}: {e}")
            return []
    
    def connect(self):
        while True:
            try:
                if not self.plc.connected:
                    self.plc.open()
                    logger.info(f"Connected to PLC at {self.ip_address}")
                return True
            except Exception as e:
                logger.error(f"Failed to connect to PLC at {self.ip_address}: {e}")
                logger.info(f"Retrying connection in {self.retry_delay} seconds...")
                time.sleep(self.retry_delay)
    
    def read_tag(self, tag_name: str):
        while True:
            try:
                if not self.plc.connected:
                    self.connect()

                result = self.plc.read(tag_name)
                
                if result.error:
                    logger.error(f"Error reading tag {tag_name}: {result.error}")
                    logger.info(f"Retrying read in {self.retry_delay} seconds...")
                    time.sleep(self.retry_delay)
                    continue
                
                return result
                
            except Exception as e:
                logger.error(f"Error reading tag {tag_name}: {e}")
                logger.info(f"Retrying in {self.retry_delay} seconds...")
                
                try:
                    self.plc.close()
                except:
                    pass
                    
                time.sleep(self.retry_delay)

    def read_all_tags(self):
        """Read all tags configured for this PLC."""
        results = {}
        for tag in self.tags:
            value = self.read_tag(tag['tag_name'])
            results[tag['tag_name']] = value
        return results

    def close(self):
        if self.plc and self.plc.connected:
            try:
                self.plc.close()
                logger.info(f"Closed connection to PLC at {self.ip_address}")
            except Exception as e:
                logger.error(f"Error closing PLC connection: {e}")

class NATSPublisher:
    def __init__(self):
        self.nc = None
        
    async def connect(self):
        try:
            self.nc = await nats.connect(
                "nats://localhost:4222",
                reconnect_time_wait=2,
                max_reconnect_attempts=-1,
                name="plc-publisher"
            )
            logger.info("Connected to NATS server")
        except Exception as e:
            logger.error(f"Failed to connect to NATS: {e}")
            
    async def publish(self, topic: str, message: str):
        try:
            if not self.nc:
                await self.connect()
            await self.nc.publish(topic, message.encode())
        except Exception as e:
            logger.error(f"Failed to publish to {topic}: {e}")

def load_config_files(config_dir: str = "config") -> List[PLCTag]:
    """Load all CSV files from config directory"""
    tags = []
    
    try:
        os.makedirs(config_dir, exist_ok=True)
        
        csv_files = [f for f in os.listdir(config_dir) if f.endswith('.csv')]
        
        if not csv_files:
            logger.warning(f"No CSV files found in {config_dir} directory")
            return tags
            
        for csv_file in csv_files:
            try:
                file_path = os.path.join(config_dir, csv_file)
                with open(file_path, 'r') as f:
                    reader = csv.DictReader(f)
                    for row in reader:
                        try:
                            tag = PLCTag(
                                topic_name=row['topic_name'],
                                ip_address=row['ip_address'],
                                tag_name=row['tag_name'],
                                update_rate=float(row['update_rate']),
                                description=row.get('description', '')  # Use get() to handle missing description
                            )
                            tags.append(tag)
                        except (KeyError, ValueError) as e:
                            logger.error(f"Error parsing row in {csv_file}: {e}")
                            continue
                logger.info(f"Loaded configuration from {csv_file}")
            except Exception as e:
                logger.error(f"Error loading {csv_file}: {e}")
                continue
                
    except Exception as e:
        logger.error(f"Error accessing config directory: {e}")
        
    return tags

async def read_plc_tags(plc: PLCReader, tags: List[PLCTag], publisher: NATSPublisher):
    """Read tags from a single PLC and publish them."""
    for tag in tags:
        result = plc.read_tag(tag.tag_name)

        if result is not None and not result.error:
            def format_value(value, tag_type):
                """Helper function to format values based on PLC data type"""
                if tag_type is None:
                    return str(value)
                
                tag_type = tag_type.upper()
                if 'BOOL' in tag_type:
                    return str(bool(value))
                elif any(t in tag_type for t in ['DINT', 'INT', 'SINT']):
                    return str(int(value))
                elif 'REAL' in tag_type:
                    return str(round(float(value), 2))
                elif 'STRING' in tag_type:
                    return str(value).strip()
                else:
                    return str(value)

            try:
                # Create metadata dictionary
                metadata = {
                    "value": None,  # Will be set below
                    "type": result.type,
                    "description": tag.description,
                    "timestamp": time.time()
                }

                # Handle array results
                if isinstance(result.value, list):
                    for i, value in enumerate(result.value):
                        formatted_value = format_value(value, result.type)
                        metadata["value"] = formatted_value
                        topic = f"{tag.topic_name}.{tag.tag_name}[{i}]"
                        await publisher.publish(topic, json.dumps(metadata))
                else:
                    # Handle single value
                    formatted_value = format_value(result.value, result.type)
                    metadata["value"] = formatted_value
                    topic = f"{tag.topic_name}.{tag.tag_name}"
                    await publisher.publish(topic, json.dumps(metadata))
            except Exception as e:
                logger.error(f"Error publishing tag {tag.tag_name}: {e}")

async def main():
    # Load configuration from all CSV files
    tags = load_config_files()
    
    # Create PLC readers (one per unique IP)
    plc_readers: Dict[str, PLCReader] = {}
    for tag in tags:
        if tag.ip_address not in plc_readers:
            plc_readers[tag.ip_address] = PLCReader(tag.ip_address)
    
    # Create NATS publisher
    publisher = NATSPublisher()
    await publisher.connect()
    
    try:
        # Main polling loop
        while True:
            start_time = time.time()
            
            # Create tasks for each PLC to read tags concurrently
            tasks = []
            for ip_address, plc in plc_readers.items():
                plc_tags = [tag for tag in tags if tag.ip_address == ip_address]
                tasks.append(read_plc_tags(plc, plc_tags, publisher))
            
            # Run all tasks concurrently
            await asyncio.gather(*tasks)
            
            # Calculate elapsed time and sleep for the remaining time
            elapsed_time = time.time() - start_time
            sleep_time = max(0, 2.5 - elapsed_time)
            await asyncio.sleep(sleep_time)
    finally:
        # Cleanup
        for plc in plc_readers.values():
            plc.close()

if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        logger.info("Shutting down...")