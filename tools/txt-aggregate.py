import os

# 🔧 Step 1: Set the path to your folder correctly
folder_path = "data/preprocessed/0"  # ⬅️ Replace this with your actual folder path

# 📂 Check if folder exists
if not os.path.isdir(folder_path):
    raise FileNotFoundError(f"❌ Folder not found: {folder_path}")

# 📄 Output file name
output_file = "aggregated.txt"
output_path = os.path.join(output_file)

# 📜 Collect all .txt files (ignore subfolder)
txt_files = [
    f for f in os.listdir(folder_path) if f.endswith(".txt") and f != output_file
]

# ⚙️ Sort for consistency
txt_files.sort()

# 🖋 Write to output file
with open(output_path, "w", encoding="utf-8") as outfile:
    for filename in txt_files:
        file_path = os.path.join(folder_path, filename)
        header = os.path.splitext(filename)[0].upper()
        print(f"📌 Adding file: {filename}")  # Log which file is being added

        outfile.write(f"===== {header} =====\n")
        with open(file_path, "r", encoding="utf-8") as in_file:
            contents = in_file.read()
            outfile.write(
                contents.strip() + "\n\n"
            )  # Remove leading/trailing blank lines

print(f"\n✅ All files combined into: {output_path}")
