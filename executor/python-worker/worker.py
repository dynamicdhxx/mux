import time


def handle_task(payload: bytes):
    print(f"[python-worker] received task: {payload.decode('utf-8')}")
    time.sleep(1)
    print("[python-worker] completed task")


def main():
    # Placeholder: wire Kafka consumer here.
    example_payload = b'{"task":"example"}'
    handle_task(example_payload)


if __name__ == "__main__":
    main()


