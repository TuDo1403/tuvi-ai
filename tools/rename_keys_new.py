import os
import json

def rename_keys_in_json(directory, containing_substring, replacement_substring):
    for filename in os.listdir(directory):
        if filename.endswith('.json'):
            filepath = os.path.join(directory, filename)
            with open(filepath, 'r', encoding='utf-8') as file:
                data = json.load(file)

            # Function to recursively rename keys
            def rename_key(d):
                if isinstance(d, dict):
                    keys_to_rename = [key for key in d.keys() if containing_substring in key]
                    for key in keys_to_rename:
                        new_key_name = key.replace(containing_substring, replacement_substring)
                        d[new_key_name] = d.pop(key)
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
    containing_substring = 'house'
    replacement_substring = 'palace'
    rename_keys_in_json(directory_path, containing_substring, replacement_substring)

