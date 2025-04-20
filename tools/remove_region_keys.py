import os
import json


def remove_key_keys_from_json(directory):
    for filename in os.listdir(directory):
        if filename.endswith(".json"):
            filepath = os.path.join(directory, filename)
            with open(filepath, "r", encoding="utf-8") as file:
                data = json.load(file)

            # Function to recursively remove 'region' keys
            def remove_key(d):
                if isinstance(d, dict):
                    if "field" in d:
                        del d["field"]
                    for key, value in d.items():
                        remove_key(value)
                elif isinstance(d, list):
                    for item in d:
                        remove_key(item)

            remove_key(data)

            with open(filepath, "w", encoding="utf-8") as file:
                json.dump(data, file, indent=4, ensure_ascii=False)


if __name__ == "__main__":
    directory_path = "data/tag/latest"
    remove_key_keys_from_json(directory_path)
