package chart_test

import (
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/tool/chart"

	"github.com/ethereum/go-ethereum/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const expectedAPIResponse = `{
  "Info": {
    "AmDuong": "Dương Nam",
    "VTMenh": 11,
    "CanNam": 0,
    "ChiNam": 8,
    "SoCuc": 0,
    "GioCC": "Bính Thân",
    "GioCCNH": 6,
    "NgayCC": "Tân Mùi",
    "NgayCCNH": 5,
    "ThangCC": "Kỷ Mão",
    "ThangCCNH": 5,
    "Gio": "Thân",
    "Ngay": 9,
    "Thang": 2,
    "Nam": "Canh Thìn",
    "NguyetHan": "1",
    "Cuc2": 3,
    "Tuoi": 26,
    "Tuoi2": 25,
    "NamHan": "Ất Tị",
    "NguHanhHan": 6,
    "Cuc": "Mộc tam cục",
    "CucNH": 3,
    "MenhCuc": "BẠCH LẠP KIM",
    "MenhCuc2": 4,
    "ChuMenh": "Liêm trinh",
    "ChuThan": "Văn xương",
    "SaoChuCuc": "Tham lang",
    "DiemHuyenKhi": "-8.01",
    "DiemCungKhi": "-8",
    "LaiNhanCung": "Tử tức",
    "NguyenThan": "Tử tức, Phu thê",
    "csrfToken": "",
    "Note": "",
    "Slug": null
  },
  "Cac_cung": [
    {
      "Name": "Phụ mẫu",
      "Than": 0,
      "SoCuc": 13,
      "Tuan": 1,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 1,
      "ChinhTinh": [
        {
          "Name": "Liêm trinh",
          "Status": "V",
          "NguHanh": 6
        }
      ],
      "nSaoTot": 6,
      "Saotot": [
        {
          "Name": "Lộc tồn",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Bác sĩ",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Long trì",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Địa giải",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Văn khúc",
          "NguHanh": 2,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Thiên việt",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 2,
      "Saoxau": [
        {
          "Name": "Quan phù",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Lưu hà",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        }
      ],
      "TrangSinh": "Tuyệt",
      "TrangSinhNH": 5,
      "ThangHan": 3,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Bào",
      "LuuTieuHanTen": "TV. Tử",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Dần",
      "CanCung": 4,
      "ChiCung": 0,
      "NguHanhCung": 2
    },
    {
      "Name": "Phúc đức",
      "Than": 0,
      "SoCuc": 23,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 0,
      "ChinhTinh": [],
      "nSaoTot": 6,
      "Saotot": [
        {
          "Name": "Lực sĩ",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Ân quang",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Hữu bật",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Nguyệt đức",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Đào hoa",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Thiên giải",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        }
      ],
      "nSaoXau": 2,
      "Saoxau": [
        {
          "Name": "Tử phù",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Kình dương",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        }
      ],
      "TrangSinh": "Thai",
      "TrangSinhNH": 5,
      "ThangHan": 4,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Mệnh",
      "LuuTieuHanTen": "TV. Thê",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Mão",
      "CanCung": 5,
      "ChiCung": 1,
      "NguHanhCung": 2
    },
    {
      "Name": "Điền trạch",
      "Than": 0,
      "SoCuc": 33,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 1,
      "ChinhTinh": [
        {
          "Name": "Phá quân",
          "Status": "Đ",
          "NguHanh": 2
        }
      ],
      "nSaoTot": 4,
      "Saotot": [
        {
          "Name": "Thanh long",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Phong cáo",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Nguyệt đức",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Hồng loan",
          "NguHanh": 2,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 6,
      "Saoxau": [
        {
          "Name": "Tuế phá",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Hỏa tinh",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        },
        {
          "Name": "Thiên hư",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên hình",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        },
        {
          "Name": "Địa võng",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Hỉ thần",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Dưỡng",
      "TrangSinhNH": 3,
      "ThangHan": 5,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. P.Mẫu",
      "LuuTieuHanTen": "TV. Bào",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Thìn",
      "CanCung": 6,
      "ChiCung": 2,
      "NguHanhCung": 5
    },
    {
      "Name": "Quan lộc",
      "Than": 1,
      "SoCuc": 43,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 1,
      "ChinhTinh": [
        {
          "Name": "Thiên đồng",
          "Status": "Đ",
          "NguHanh": 2
        }
      ],
      "nSaoTot": 7,
      "Saotot": [
        {
          "Name": "Long đức",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Hồng loan",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Thiên tài",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên quan",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Văn tinh",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Đẩu quân",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Thiên mã",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 3,
      "Saoxau": [
        {
          "Name": "Tiểu hao",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": "H"
        },
        {
          "Name": "Hóa kỵ",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Thiên hư",
          "NguHanh": 2,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Trường sinh",
      "TrangSinhNH": 2,
      "ThangHan": 6,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Phúc",
      "LuuTieuHanTen": "TV. Mệnh",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Tị",
      "CanCung": 7,
      "ChiCung": 3,
      "NguHanhCung": 5
    },
    {
      "Name": "Nô bộc",
      "Than": 0,
      "SoCuc": 53,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 2,
      "ChinhTinh": [
        {
          "Name": "Vũ khúc",
          "Status": "V",
          "NguHanh": 4
        },
        {
          "Name": "Thiên phủ",
          "Status": "M",
          "NguHanh": 5
        }
      ],
      "nSaoTot": 5,
      "Saotot": [
        {
          "Name": "Tướng quân",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Văn khúc",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        },
        {
          "Name": "Hóa quyền",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Thiên khôi",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Long đức",
          "NguHanh": 2,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 3,
      "Saoxau": [
        {
          "Name": "Bạch hổ",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 0,
          "Status": "H"
        },
        {
          "Name": "Thiên thương",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Đẩu quân",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Mộc dục",
      "TrangSinhNH": 2,
      "ThangHan": 7,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Điền",
      "LuuTieuHanTen": "TV. P.Mẫu",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Ngọ",
      "CanCung": 8,
      "ChiCung": 4,
      "NguHanhCung": 6
    },
    {
      "Name": "Thiên di",
      "Than": 0,
      "SoCuc": 63,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 2,
      "ChinhTinh": [
        {
          "Name": "Thái dương",
          "Status": "Đ",
          "NguHanh": 6
        },
        {
          "Name": "Thái âm",
          "Status": "Đ",
          "NguHanh": 2
        }
      ],
      "nSaoTot": 8,
      "Saotot": [
        {
          "Name": "Phúc đức",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Tấu thư",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Tam thai",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Bát tọa",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên đức",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Đường phù",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Hóa khoa",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Hóa lộc",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 5,
      "Saoxau": [
        {
          "Name": "Quả tú",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Phá toái",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Hóa kỵ",
          "NguHanh": 2,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Bạch hổ",
          "NguHanh": 4,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Thiên khốc",
          "NguHanh": 2,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Quan đới",
      "TrangSinhNH": 4,
      "ThangHan": 8,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Quan",
      "LuuTieuHanTen": "TV. Phúc",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Mùi",
      "CanCung": 9,
      "ChiCung": 5,
      "NguHanhCung": 6
    },
    {
      "Name": "Tật ách",
      "Than": 0,
      "SoCuc": 73,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 1,
      "ChinhTinh": [
        {
          "Name": "Tham lang",
          "Status": "Đ",
          "NguHanh": 2
        }
      ],
      "nSaoTot": 8,
      "Saotot": [
        {
          "Name": "Văn xương",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        },
        {
          "Name": "Thiên việt",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Thiên y",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thai phụ",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên mã",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": "Đ"
        },
        {
          "Name": "Thiên trù",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Phúc đức",
          "NguHanh": 5,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Thiên đức",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 8,
      "Saoxau": [
        {
          "Name": "Điếu khách",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Phi liêm",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Linh tinh",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": "Đ"
        },
        {
          "Name": "Thiên khốc",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên riêu",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": "Đ"
        },
        {
          "Name": "Thiên sứ",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Đà la",
          "NguHanh": 4,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Kiếp sát",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Lâm quan",
      "TrangSinhNH": 4,
      "ThangHan": 9,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Nô",
      "LuuTieuHanTen": "TV. Điền",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Thân",
      "CanCung": 8,
      "ChiCung": 6,
      "NguHanhCung": 5
    },
    {
      "Name": "Tài bạch",
      "Than": 0,
      "SoCuc": 83,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 2,
      "ChinhTinh": [
        {
          "Name": "Thiên cơ",
          "Status": "M",
          "NguHanh": 3
        },
        {
          "Name": "Cự môn",
          "Status": "M",
          "NguHanh": 2
        }
      ],
      "nSaoTot": 5,
      "Saotot": [
        {
          "Name": "Trực phù",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Hỉ thần",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên thọ",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Hóa lộc",
          "NguHanh": 3,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "L.Lộc tồn",
          "NguHanh": 5,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 1,
      "Saoxau": [
        {
          "Name": "Địa không",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        }
      ],
      "TrangSinh": "Đế vượng",
      "TrangSinhNH": 4,
      "ThangHan": 10,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Di",
      "LuuTieuHanTen": "TV. Quan",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Dậu",
      "CanCung": 9,
      "ChiCung": 7,
      "NguHanhCung": 5
    },
    {
      "Name": "Tử tức",
      "Than": 0,
      "SoCuc": 93,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 2,
      "ChinhTinh": [
        {
          "Name": "Tử vi",
          "Status": "V",
          "NguHanh": 5
        },
        {
          "Name": "Thiên tướng",
          "Status": "V",
          "NguHanh": 2
        }
      ],
      "nSaoTot": 3,
      "Saotot": [
        {
          "Name": "Quốc ấn",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Hoa cái",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Hóa khoa",
          "NguHanh": 3,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 4,
      "Saoxau": [
        {
          "Name": "Thái tuế",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Bệnh phù",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên la",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Kình dương",
          "NguHanh": 4,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Suy",
      "TrangSinhNH": 2,
      "ThangHan": 11,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Tật",
      "LuuTieuHanTen": "TV. Nô",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Tuất",
      "CanCung": 0,
      "ChiCung": 8,
      "NguHanhCung": 4
    },
    {
      "Name": "Phu thê",
      "Than": 0,
      "SoCuc": 103,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 1,
      "ChinhTinh": [
        {
          "Name": "Thiên lương",
          "Status": "H",
          "NguHanh": 3
        }
      ],
      "nSaoTot": 5,
      "Saotot": [
        {
          "Name": "Thiếu dương",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": "Đ"
        },
        {
          "Name": "Thiên quý",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Tả phù",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Thiên hỉ",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Hóa quyền",
          "NguHanh": 3,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 5,
      "Saoxau": [
        {
          "Name": "Đại hao",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": "H"
        },
        {
          "Name": "Cô thần",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Kiếp sát",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên không",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Thái tuế",
          "NguHanh": 6,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Bệnh",
      "TrangSinhNH": 6,
      "ThangHan": 12,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Tài",
      "LuuTieuHanTen": "TV. Di",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Hợi",
      "CanCung": 1,
      "ChiCung": 9,
      "NguHanhCung": 4
    },
    {
      "Name": "Huynh đệ",
      "Than": 0,
      "SoCuc": 113,
      "Tuan": 0,
      "Triet": 1,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 1,
      "ChinhTinh": [
        {
          "Name": "Thất sát",
          "Status": "M",
          "NguHanh": 4
        }
      ],
      "nSaoTot": 5,
      "Saotot": [
        {
          "Name": "Thiên khôi",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": ""
        },
        {
          "Name": "Phượng các",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Giải thần",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Thiên phúc",
          "NguHanh": 5,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Văn xương",
          "NguHanh": 4,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "nSaoXau": 3,
      "Saoxau": [
        {
          "Name": "Tang môn",
          "NguHanh": 3,
          "Type": 3,
          "Highline": 0,
          "Status": "H"
        },
        {
          "Name": "Phục binh",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "L.Đào hoa",
          "NguHanh": 3,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Tử",
      "TrangSinhNH": 2,
      "ThangHan": 1,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Tử",
      "LuuTieuHanTen": "TV. Tật",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Tí",
      "CanCung": 2,
      "ChiCung": 10,
      "NguHanhCung": 3
    },
    {
      "Name": "Mệnh",
      "Than": 0,
      "SoCuc": 3,
      "Tuan": 0,
      "Triet": 0,
      "LuuTuan": 0,
      "LuuTriet": 0,
      "nChinhTinh": 0,
      "ChinhTinh": [],
      "nSaoTot": 1,
      "Saotot": [
        {
          "Name": "Thiếu âm",
          "NguHanh": 2,
          "Type": 3,
          "Highline": 0,
          "Status": "H"
        }
      ],
      "nSaoXau": 4,
      "Saoxau": [
        {
          "Name": "Quan phủ",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 0,
          "Status": ""
        },
        {
          "Name": "Đà la",
          "NguHanh": 4,
          "Type": 3,
          "Highline": 1,
          "Status": "Đ"
        },
        {
          "Name": "Địa kiếp",
          "NguHanh": 6,
          "Type": 3,
          "Highline": 1,
          "Status": "H"
        },
        {
          "Name": "L.Tang môn",
          "NguHanh": 3,
          "Type": 6,
          "Highline": 1,
          "Status": ""
        }
      ],
      "TrangSinh": "Mộ",
      "TrangSinhNH": 5,
      "ThangHan": 2,
      "LuuDaiHan": 1,
      "LuuDaiHanTen": "ĐV. Thê",
      "LuuTieuHanTen": "TV. Tài",
      "LocNhap": null,
      "KyNhap": null,
      "QuyenNhap": null,
      "KhoaNhap": null,
      "TieuHan": "Sửu",
      "CanCung": 3,
      "ChiCung": 11,
      "NguHanhCung": 3
    }
  ]
}`

// TestAPIClientIntegration tests the actual API client with real API calls
// This test validates that the curl command parameters work correctly with our client
func TestAPIClientIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	client := chart.NewAPIClient(getTestConfig(log.LevelInfo))
	require.NotNil(t, client, "APIClient should be created successfully")

	// Create request matching the curl command parameters
	req := chart.ChartRequest{
		Name:          "Tử Vi Cổ Học", // from hoten parameter (URL encoded)
		Solar:         1,              // from isDuong=1
		Male:          1,              // from isNam=1
		EarthlyBranch: 0,              // from gio=0
		Day:           14,             // from ngay=14
		Month:         3,              // from thang=3
		Year:          2000,           // from nam=2000
		Hour:          15,             // from gioDH=15
		Minute:        45,             // from gioDM=45
		TargetYear:    2025,           // from namHan=2025
	}

	t.Run("FetchChart", func(t *testing.T) {
		rawData, err := client.FetchChart(req)
		require.NoError(t, err, "API call should succeed")
		require.NotNil(t, rawData, "Response should not be nil")

		// Validate the response structure
		assert.NotEmpty(t, rawData.Info.YinYang, "YinYang should not be empty")
		assert.NotEmpty(t, rawData.Info.Year, "Year should not be empty")
		assert.NotEmpty(t, rawData.Info.Fate, "Fate should not be empty")
		assert.NotEmpty(t, rawData.Info.DestinyRuler, "DestinyRuler should not be empty")
		assert.NotEmpty(t, rawData.Palaces, "Palaces should not be empty")

		// Validate that we get exactly 12 palaces (standard in TuVi)
		assert.Equal(t, 12, len(rawData.Palaces), "Should have 12 palaces in a complete TuVi chart")

		// Note: The API may convert between solar and lunar calendars, so the returned date
		// might not exactly match the input date. We validate that we get reasonable values.
		assert.Greater(t, rawData.Info.Day, 0, "Day should be positive")
		assert.LessOrEqual(t, rawData.Info.Day, 31, "Day should be <= 31")
		assert.Greater(t, rawData.Info.Month, 0, "Month should be positive")
		assert.LessOrEqual(t, rawData.Info.Month, 12, "Month should be <= 12")

		// Validate that each palace has required fields
		for i, palace := range rawData.Palaces {
			assert.NotEmpty(t, palace.Name, "Palace %d should have a name", i)
			assert.NotEmpty(t, palace.GetLifeCycleStar(), "Palace %d should have a LifeCycle", i)
			assert.NotEmpty(t, palace.YearlyPeriod, "Palace %d should have a YearlyPeriod", i)

			// Validate star arrays consistency
			// Special case: If API has 0 main stars but GetMainStars() returns VCD, that's correct TuVi behavior
			if palace.NumMainStars == 0 && len(palace.GetMainStars()) == 1 && palace.GetMainStars()[0].Name == "Vô chính diệu" {
				// This is expected - empty palaces get VCD automatically
			} else {
				assert.GreaterOrEqual(t, palace.NumMainStars, len(palace.GetMainStars()),
					"NumMainStars should be >= actual MainStars length for palace %s", palace.Name)
			}
			assert.GreaterOrEqual(t, palace.GetNumGoodStars(), len(palace.GetGoodStars()),
				"NumGoodStars should be >= actual GoodStars length for palace %s", palace.Name)
			assert.GreaterOrEqual(t, palace.GetNumBadStars(), len(palace.GetBadStars()),
				"NumBadStars should be >= actual BadStars length for palace %s", palace.Name)

			// Special stars that can have Unknown element (value 7)
			specialStars := map[string]bool{
				"Vô chính diệu": true,
				"Tuần":          true,
				"Triệt":         true,
			}

			// Validate all stars have valid elements
			for _, star := range palace.GetMainStars() {
				if specialStars[star.Name] {
					assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 7,
						"Special main star %s element should be between 1-7", star.Name)
				} else {
					assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 6,
						"Main star %s element should be between 1-6", star.Name)
				}
			}
			for _, star := range palace.GetGoodStars() {
				if specialStars[star.Name] {
					assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 7,
						"Special good star %s element should be between 1-7", star.Name)
				} else {
					assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 6,
						"Good star %s element should be between 1-6", star.Name)
				}
			}
			for _, star := range palace.GetBadStars() {
				if specialStars[star.Name] {
					assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 7,
						"Special bad star %s element should be between 1-7", star.Name)
				} else {
					assert.True(t, int(star.Element) >= 1 && int(star.Element) <= 6,
						"Bad star %s element should be between 1-6", star.Name)
				}
			}
		}

		// Log some key information for manual verification
		t.Logf("Chart Info: %s born on %d/%d/%s, Age: %d, Fate: %s",
			rawData.Info.YinYang, rawData.Info.Day, rawData.Info.Month, rawData.Info.Year,
			rawData.Info.LunarAge, rawData.Info.Fate)
		t.Logf("Destiny Ruler: %s, Body Ruler: %s", rawData.Info.DestinyRuler, rawData.Info.BodyRuler)
		t.Logf("Number of palaces: %d", len(rawData.Palaces))

		// Validate specific expected values from the real response
		assert.Equal(t, "Dương Nam", rawData.Info.YinYang, "YinYang should match expected")
		assert.Equal(t, "Mộc tam cục", rawData.Info.Fate, "Fate should match expected")
		assert.Equal(t, "Liêm trinh", rawData.Info.DestinyRuler, "DestinyRuler should match expected")
		assert.Equal(t, "Văn xương", rawData.Info.BodyRuler, "BodyRuler should match expected")
		assert.Equal(t, 26, rawData.Info.LunarAge, "LunarAge should match expected")
		assert.Equal(t, 25, rawData.Info.SolarAge, "SolarAge should match expected")
	})
	t.Run("CorrectParseData", func(t *testing.T) {
		// Define the expected sample response inline since sampleAPIResponse is not exported

		var expected chart.RawChartData
		err := json.Unmarshal([]byte(expectedAPIResponse), &expected)
		require.NoError(t, err, "Failed to unmarshal API response")

		got, err := client.FetchChart(req)
		require.NoError(t, err, "Failed to fetch chart")

		// Compare Info section field by field for perfect match
		assert.Equal(t, expected.Info.YinYang, got.Info.YinYang, "YinYang should match")
		assert.Equal(t, expected.Info.AscendantPos, got.Info.AscendantPos, "AscendantPos should match")
		assert.Equal(t, expected.Info.YearlyStem, got.Info.YearlyStem, "YearlyStem should match")
		assert.Equal(t, expected.Info.YearlyBranch, got.Info.YearlyBranch, "YearlyBranch should match")
		assert.Equal(t, expected.Info.Division, got.Info.Division, "Division should match")
		assert.Equal(t, expected.Info.HourStemBranch, got.Info.HourStemBranch, "HourStemBranch should match")
		assert.Equal(t, expected.Info.DayStemBranch, got.Info.DayStemBranch, "DayStemBranch should match")
		assert.Equal(t, expected.Info.DayStemBranchStr, got.Info.DayStemBranchStr, "DayStemBranchStr should match")
		assert.Equal(t, expected.Info.DayStemBranchElem, got.Info.DayStemBranchElem, "DayStemBranchElem should match")
		assert.Equal(t, expected.Info.MonthStemBranch, got.Info.MonthStemBranch, "MonthStemBranch should match")
		assert.Equal(t, expected.Info.MonthStemBranchEl, got.Info.MonthStemBranchEl, "MonthStemBranchEl should match")
		assert.Equal(t, expected.Info.Time, got.Info.Time, "Time should match")
		assert.Equal(t, expected.Info.Day, got.Info.Day, "Day should match")
		assert.Equal(t, expected.Info.Month, got.Info.Month, "Month should match")
		assert.Equal(t, expected.Info.Year, got.Info.Year, "Year should match")
		assert.Equal(t, expected.Info.MonthlyPeriod, got.Info.MonthlyPeriod, "MonthlyPeriod should match")
		assert.Equal(t, expected.Info.Division2, got.Info.Division2, "Division2 should match")
		assert.Equal(t, expected.Info.LunarAge, got.Info.LunarAge, "LunarAge should match")
		assert.Equal(t, expected.Info.SolarAge, got.Info.SolarAge, "SolarAge should match")
		assert.Equal(t, expected.Info.YearlyPeriod, got.Info.YearlyPeriod, "YearlyPeriod should match")
		assert.Equal(t, expected.Info.YearlyPeriodElem, got.Info.YearlyPeriodElem, "YearlyPeriodElem should match")
		assert.Equal(t, expected.Info.Fate, got.Info.Fate, "Fate should match")
		assert.Equal(t, expected.Info.FateElem, got.Info.FateElem, "FateElem should match")
		assert.Equal(t, expected.Info.DestinyFate, got.Info.DestinyFate, "DestinyFate should match")
		assert.Equal(t, expected.Info.SelfElement, got.Info.SelfElement, "SelfElement should match")
		assert.Equal(t, expected.Info.DestinyRuler, got.Info.DestinyRuler, "DestinyRuler should match")
		assert.Equal(t, expected.Info.BodyRuler, got.Info.BodyRuler, "BodyRuler should match")
		assert.Equal(t, expected.Info.FateStarRuler, got.Info.FateStarRuler, "FateStarRuler should match")
		assert.Equal(t, expected.Info.MysticalPoint, got.Info.MysticalPoint, "MysticalPoint should match")
		assert.Equal(t, expected.Info.PalacePoint, got.Info.PalacePoint, "PalacePoint should match")
		assert.Equal(t, expected.Info.ReceptionPalace, got.Info.ReceptionPalace, "ReceptionPalace should match")
		assert.Equal(t, expected.Info.OriginalBody, got.Info.OriginalBody, "OriginalBody should match")

		// Compare Palaces section - ensure exact count match
		require.Equal(t, len(expected.Palaces), len(got.Palaces), "Number of palaces should match exactly")

		// Compare each palace field by field
		for i, expectedPalace := range expected.Palaces {
			gotPalace := got.Palaces[i]

			assert.Equal(t, expectedPalace.GetName(), gotPalace.GetName(), "Palace %d Name should match", i)
			assert.Equal(t, expectedPalace.GetBody(), gotPalace.GetBody(), "Palace %d Body should match", i)
			assert.Equal(t, expectedPalace.GetDecadePeriod(), gotPalace.GetDecadePeriod(), "Palace %d DecadePeriod should match", i)
			assert.Equal(t, expectedPalace.GetPatrol(), gotPalace.GetPatrol(), "Palace %d Patrol should match", i)
			assert.Equal(t, expectedPalace.GetWithdrawal(), gotPalace.GetWithdrawal(), "Palace %d Withdrawal should match", i)
			assert.Equal(t, expectedPalace.GetFlowingDecade(), gotPalace.GetFlowingDecade(), "Palace %d FlowingDecade should match", i)
			assert.Equal(t, expectedPalace.GetFlowingDestroy(), gotPalace.GetFlowingDestroy(), "Palace %d FlowingDestroy should match", i)
			assert.Equal(t, expectedPalace.GetNumMainStars(), gotPalace.GetNumMainStars(), "Palace %d NumMainStars should match", i)
			assert.Equal(t, expectedPalace.GetNumGoodStars(), gotPalace.GetNumGoodStars(), "Palace %d NumGoodStars should match", i)
			assert.Equal(t, expectedPalace.GetNumBadStars(), gotPalace.GetNumBadStars(), "Palace %d NumBadStars should match", i)
			assert.Equal(t, expectedPalace.GetLifeCycleStar(), gotPalace.GetLifeCycleStar(), "Palace %d LifeCycle should match", i)
			assert.Equal(t, expectedPalace.GetLifeCycleElem(), gotPalace.GetLifeCycleElem(), "Palace %d LifeCycleElem should match", i)
			assert.Equal(t, expectedPalace.GetMonthlyPeriod(), gotPalace.GetMonthlyPeriod(), "Palace %d MonthlyPeriod should match", i)
			assert.Equal(t, expectedPalace.GetFlowingDecadeP(), gotPalace.GetFlowingDecadeP(), "Palace %d FlowingDecadeP should match", i)
			assert.Equal(t, expectedPalace.GetFlowingDecadeN(), gotPalace.GetFlowingDecadeN(), "Palace %d FlowingDecadeN should match", i)
			assert.Equal(t, expectedPalace.GetFlowingYearlyN(), gotPalace.GetFlowingYearlyN(), "Palace %d FlowingYearlyN should match", i)
			assert.Equal(t, expectedPalace.GetWealthIn(), gotPalace.GetWealthIn(), "Palace %d WealthIn should match", i)
			assert.Equal(t, expectedPalace.GetTabooIn(), gotPalace.GetTabooIn(), "Palace %d TabooIn should match", i)
			assert.Equal(t, expectedPalace.GetPowerIn(), gotPalace.GetPowerIn(), "Palace %d PowerIn should match", i)
			assert.Equal(t, expectedPalace.GetFameIn(), gotPalace.GetFameIn(), "Palace %d FameIn should match", i)
			assert.Equal(t, expectedPalace.GetYearlyPeriod(), gotPalace.GetYearlyPeriod(), "Palace %d YearlyPeriod should match", i)
			assert.Equal(t, expectedPalace.GetPalaceStem(), gotPalace.GetPalaceStem(), "Palace %d PalaceStem should match", i)
			assert.Equal(t, expectedPalace.GetPalaceBranch(), gotPalace.GetPalaceBranch(), "Palace %d PalaceBranch should match", i)
			assert.Equal(t, expectedPalace.GetPalaceElement(), gotPalace.GetPalaceElement(), "Palace %d PalaceElement should match", i)

			// Compare star arrays - exact match required
			require.Equal(t, len(expectedPalace.GetMainStars()), len(gotPalace.GetMainStars()),
				"Palace %d MainStars count should match exactly", i)
			for j, expectedStar := range expectedPalace.GetMainStars() {
				gotStar := gotPalace.GetMainStars()[j]
				assert.Equal(t, expectedStar.Name, gotStar.Name, "Palace %d MainStar %d Name should match", i, j)
				assert.Equal(t, expectedStar.Element, gotStar.Element, "Palace %d MainStar %d Element should match", i, j)
				assert.Equal(t, expectedStar.Type, gotStar.Type, "Palace %d MainStar %d Type should match", i, j)
				assert.Equal(t, expectedStar.Highlight, gotStar.Highlight, "Palace %d MainStar %d Highlight should match", i, j)
				assert.Equal(t, expectedStar.Status, gotStar.Status, "Palace %d MainStar %d Status should match", i, j)
			}

			require.Equal(t, len(expectedPalace.GetGoodStars()), len(gotPalace.GetGoodStars()),
				"Palace %d GoodStars count should match exactly", i)
			for j, expectedStar := range expectedPalace.GetGoodStars() {
				gotStar := gotPalace.GetGoodStars()[j]
				assert.Equal(t, expectedStar.Name, gotStar.Name, "Palace %d GoodStar %d Name should match", i, j)
				assert.Equal(t, expectedStar.Element, gotStar.Element, "Palace %d GoodStar %d Element should match", i, j)
				assert.Equal(t, expectedStar.Type, gotStar.Type, "Palace %d GoodStar %d Type should match", i, j)
				assert.Equal(t, expectedStar.Highlight, gotStar.Highlight, "Palace %d GoodStar %d Highlight should match", i, j)
				assert.Equal(t, expectedStar.Status, gotStar.Status, "Palace %d GoodStar %d Status should match", i, j)
			}

			require.Equal(t, len(expectedPalace.GetBadStars()), len(gotPalace.GetBadStars()),
				"Palace %d BadStars count should match exactly", i)
			for j, expectedStar := range expectedPalace.GetBadStars() {
				gotStar := gotPalace.GetBadStars()[j]
				assert.Equal(t, expectedStar.Name, gotStar.Name, "Palace %d BadStar %d Name should match", i, j)
				assert.Equal(t, expectedStar.Element, gotStar.Element, "Palace %d BadStar %d Element should match", i, j)
				assert.Equal(t, expectedStar.Type, gotStar.Type, "Palace %d BadStar %d Type should match", i, j)
				assert.Equal(t, expectedStar.Highlight, gotStar.Highlight, "Palace %d BadStar %d Highlight should match", i, j)
				assert.Equal(t, expectedStar.Status, gotStar.Status, "Palace %d BadStar %d Status should match", i, j)
			}
		}

		t.Logf("Perfect match verification completed: Info section and %d palaces with all stars", len(expected.Palaces))
	})
}

// TestAPIClientErrorHandling tests how the client handles various error conditions
func TestAPIClientErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	client := chart.NewAPIClient(getTestConfig(log.LevelInfo))

	t.Run("InvalidDate", func(t *testing.T) {
		// Test with invalid date
		req := chart.ChartRequest{
			Name:          "Test",
			Solar:         1,
			Male:          1,
			EarthlyBranch: 0,
			Day:           32,   // Invalid day
			Month:         13,   // Invalid month
			Year:          1800, // Very old year
			Hour:          25,   // Invalid hour
			Minute:        70,   // Invalid minute
			TargetYear:    2025,
		}

		// Note: The external API might still return data even with invalid inputs
		// This is more about testing our client's robustness
		rawData, err := client.FetchChart(req)
		if err != nil {
			t.Logf("Expected error with invalid date: %v", err)
		} else {
			t.Logf("API returned data even with invalid inputs, which is acceptable")
			require.NotNil(t, rawData, "If no error, data should not be nil")
		}
	})
}

// TestChartServiceIntegration tests the complete chart service with real API
func TestChartServiceIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	service := chart.NewService(getTestConfig(log.LevelInfo))
	require.NotNil(t, service, "Service should be created successfully")

	// Create UserInfo matching the curl command
	userInfo := chart.UserInfo{
		Solar:         1,  // Solar calendar
		Male:          1,  // Male
		EarthlyBranch: 0,  // Hour in earthly branch format
		Hour:          15, // 15:45
		Minute:        45,
		Day:           14, // March 14, 2000
		Month:         3,
		Year:          2000,
		TargetYear:    2025, // Analysis for 2025
	}

	t.Run("GenerateChart", func(t *testing.T) {
		chart, err := service.GenerateChart(context.Background(), userInfo)
		require.NoError(t, err, "Chart generation should succeed")
		require.NotNil(t, chart, "Chart should not be nil")

		// Validate chart structure
		assert.NotEmpty(t, chart.Info.YinYang, "Chart should have YinYang")
		assert.NotEmpty(t, chart.Info.Fate, "Chart should have Fate")
		assert.NotEmpty(t, chart.Palaces, "Chart should have palaces")
		assert.Equal(t, userInfo, chart.UserInfo, "UserInfo should be preserved")

		// Validate chart analysis
		details, err := service.AnalyzeChart(chart)
		require.NoError(t, err, "Chart analysis should succeed")
		require.NotNil(t, details, "Chart details should not be nil")

		t.Logf("Generated chart for: %s", chart.Info.YinYang)
		t.Logf("Fate: %s", chart.Info.Fate)
		t.Logf("Number of palaces: %d", len(chart.Palaces))
	})
}
