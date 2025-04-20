import json
import os

def count_keys_in_json(file_path):
    """Count the number of top-level keys in a JSON file."""
    with open(file_path, 'r', encoding='utf-8') as file:
        data = json.load(file)
        if isinstance(data, dict):
            return len(data.keys())
        return 0

def main():
    directory = "data/tag/latest/"
    json_files = [
        "sao-thai-phu-va-phong-cao.json",
        "sao-thien-khoi-va-thien-viet.json",
        "sao-thien-luong.json",
        "sao-ta-phu-va-huu-bat.json",
        "han-pha-san.json",
        "cung-no-boc.json",
        "vong-am-long-truc.json",
        "phuong-phap-luan.json",
        "vong-trang-sinh.json",
        "cung-phu-the.json",
        "sao-an-quang-va-thien-quy.json",
        "sao-thien-co.json",
        "luan-han-bai-1.json",
        "han-tu-toi.json",
        "cung-tat-ach.json",
        "6-sao.json",
        "vong-dao-khong-sat.json",
        "so-giau.json",
        "luan-dai-han-10-nam.json",
        "han-hi-tin.json",
        "vong-loc-ton.json",
        "sao-thien-tuong.json",
        "sao-that-sat.json",
        "han-ly-hon.json",
        "sao-linh-tinh-va-hoa-tinh.json",
        "sao-liem-trinh.json",
        "sao-hoa-quyen.json",
        "cung-quan-loc.json",
        "lgbt.json",
        "bo-tu-linh.json",
        "song-hao.json",
        "sao-quoc-an-va-tuong-quan.json",
        "tuan-triet.json",
        "so-buon-ban.json",
        "nghiem-ly-thuc-chien.json",
        "sao-tu-vi.json",
        "sao-co-than-va-qua-tu.json",
        "so-chuyen-mon-nghien-cuu.json",
        "sao-hoa-loc.json",
        "sao-tam-thai-bat-toa.json",
        "sao-van-xuong-va-van-khuc.json",
        "phep-hoi-sao.json",
        "cac-bo-sao-luu.json",
        "lam-quan-lon.json",
        "sao-thai-am-va-thai-duong.json",
        "cung-vcd.json",
        "sao-cu-mon.json",
        "sao-dao-hoa-va-hong-loan.json",
        "cung-tai.json",
        "muon-hoc-tu-vi-nen-nghe-video-nay.json",
        "sao-thien-phuc.json",
        "sao-tham-lang.json",
        "vong-thai-tue.json",
        "han-chet.json",
        "sao-thien-dong.json",
        "khong-kiep.json",
        "sao-vu-khuc.json",
        "sao-loc-ton-va-kinh-duong-va-da-la.json",
        "sao-thien-quan-va-thien-phuc.json",
        "vong-tang-tue-dieu.json",
        "cach-xem-han.json",
        "sao-hoa-ky.json",
        "han-chet-tu.json",
        "bandicam.json",
        "sao-pha-quan.json",
        "hinh-dieu-y.json"
    ]

    for json_file in json_files:
        file_path = os.path.join(directory, json_file)
        if os.path.exists(file_path):
            key_count = count_keys_in_json(file_path)
            if key_count > 16:
                print(f'{json_file} has {key_count} keys.')

if __name__ == "__main__":
    main()

