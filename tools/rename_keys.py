import os
import json

def rename_keys_in_json(directory, old_key, new_key):
    for filename in os.listdir(directory):
        if filename.endswith('.json'):
            filepath = os.path.join(directory, filename)
            with open(filepath, 'r', encoding='utf-8') as file:
                data = json.load(file)

            # Function to recursively rename keys
            def rename_key(d):
                if isinstance(d, dict):
                    if old_key in d:
                        d[new_key] = d.pop(old_key)
                    for key, value in d.items():
                        rename_key(value)
                elif isinstance(d, list):
                    for item in d:
                        rename_key(item)

            rename_key(data)

            with open(filepath, 'w', encoding='utf-8') as file:
                json.dump(data, file, indent=4, ensure_ascii=False)

if __name__ == "__main__":
    directory_path = 'data/tag/latest'
    old_key = 'x'
    new_key = 'y'
    rename_keys_in_json(directory_path, old_key, new_key)

