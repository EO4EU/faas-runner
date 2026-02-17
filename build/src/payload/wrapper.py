import os
import sys
import json
from payload import main


class HidePrints:
    def __enter__(self):
        self._stdout = sys.stdout
        sys.stdout = open(os.devnull, "w")

    def __exit__(self, exc_type, exc_val, exc_tb):
        sys.stdout.close()
        sys.stdout = self._stdout


if __name__ == "__main__":
    output = []
    with HidePrints():
        output = main(json.loads(input()))
    print(json.dumps([str(path) for path in output]), end = "")
