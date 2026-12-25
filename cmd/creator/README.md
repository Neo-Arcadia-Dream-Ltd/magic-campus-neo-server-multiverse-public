# Neo Multiverse Creator Studio

Chạy `bin/neo-creator.exe` từ Windows rồi mở <http://127.0.0.1:8787/>.
Không chạy hai tiến trình cùng thư mục dữ liệu. Chọn tiếng Việt, English,
简体中文, Español hoặc हिन्दी trên thanh đầu trang rồi bấm ✓. Trình duyệt
lưu ngôn ngữ đã chọn. Xem hướng dẫn build ở cuối tài liệu.

## Tạo máy chủ và đăng asset

1. Trong **Máy chủ**, nhập tên, giới hạn kết nối, kích thước gói RTMP
   và mức nhật ký. Bấm **Tạo máy chủ**. Chọn lại cấu hình để sửa hoặc
   tải tệp biến môi trường cho tiến trình Go. Đây là cấu hình monolith,
   chưa cấp phát tài nguyên. Trình vận hành cần nạp tệp vào môi trường
   của gameserver và cung cấp riêng DB, Redis, thông tin xác thực và cổng.
2. Trong **Asset**, chọn server, tải PNG, JPEG, GIF, JSON, MP3 hoặc OGG
   tối đa 20 MiB mỗi tệp. Chọn đúng một cơ sở quyền và xác nhận lời khai.
   Chọn Private để giữ riêng, hoặc chọn miễn phí hay 0,20–20 USD mỗi tháng.
   Bấm vào tên tệp để đổi giá hoặc tải về. Tệp chưa được phát hành tự động.
3. Trong **Doanh thu**, nhập doanh thu năm để xem từng bậc theo
   [phụ lục](../../COMMERCIAL-SCHEDULE.md). Số nhập thử không sửa sổ đối soát.

## Chống tải trùng

Khi khởi động, Studio đọc từng asset đã đăng ký trong servers.json của mọi
tài khoản thuộc NEO_DATA, tính SHA-256 trên nội dung .blob và bổ sung
trường SHA256 còn thiếu. Chỉ mục giá trong RAM được cập nhật sau khi lưu
thành công. Không đọc tài sản game gốc chưa đăng ký hoặc tệp mồ côi.
Chỉ chạy một tiến trình cho mỗi kho. Không sửa tệp kho khi Studio đang chạy.

Trong bản local, vào Asset → Quét lại kho asset. Khi đã dừng Studio, có thể
chạy `bin/neo-creator.exe -scan-assets`. Nếu tệp đã đăng ký bị mất, sai kích
thước hoặc sai mã băm, kiểm tra nhật ký và khôi phục từ bản sao lưu trước
khi quét lại. Công cụ không tự xóa hay đổi giá bản đã có.

Tệp Private không được bán. Các tệp này chỉ so trùng trong phạm vi riêng
của tài khoản, tránh tiết lộ tệp riêng qua kết quả đối chiếu giá toàn hệ thống.
Với tệp chia sẻ, giá mới phải thấp hơn giá thấp nhất của các bản có cùng SHA-256, kể cả
khi đổi tên hoặc tải từ tài khoản khác. Tăng giá phải thỏa điều kiện này
sau khi loại chính bản đang sửa. Giảm giá bản có sẵn vẫn được phép.
Mốc thấp nhất cho bản trả phí là 0,20 USD/tháng. Nếu bản rẻ nhất đã miễn
phí thì không nhận thêm bản trùng. SHA-256 chỉ phát hiện các tệp giống
từng byte, không kiểm tra quyền sở hữu hoặc mã độc.

## Lưu trữ và tài khoản

Mặc định, dịch vụ chỉ lắng nghe 127.0.0.1:8787 với tài khoản local, không
đăng nhập. Chỉ dùng trên máy cá nhân tin cậy. Không chuyển tiếp cổng này
ra Internet. Dữ liệu nằm ở `%APPDATA%\NeoMultiverse\Creator\account-local`
trên Windows hoặc đặt thư mục gốc bằng `NEO_DATA`. Mỗi thư mục account
chứa servers.json và các tệp .blob đặt tên theo ID. Sao lưu cả thư mục.

Khi thử sau gateway trên cùng máy, đặt đồng thời NEO_ORIGIN là origin HTTPS
không có dấu / cuối và NEO_GATEWAY_KEY là bí mật ngẫu nhiên tối thiểu
32 ký tự. Gateway xác thực người dùng, xóa các header X-Neo-* do client gửi,
tự gán X-Neo-Key và X-Neo-Account là ID tài khoản duy nhất, ổn định, gồm
chữ thường ASCII, số, gạch nối hoặc gạch dưới, bắt đầu bằng chữ hoặc số,
không dùng local. Giữ nguyên Origin của trình duyệt. Không đưa khóa vào
frontend. Cần bổ sung hạn mức lưu trữ, kiểm duyệt, quét tệp và giới hạn
tần suất tại gateway trước khi mở cho công chúng.

## Sổ đối soát chỉ đọc

Hệ thống thu tiền tin cậy ghi nguyên tử tệp payments.json trong thư mục
account tương ứng. Ví dụ một giao dịch 3.000 USD, thay ServerID bằng ID
thực trong servers.json và Year bằng năm giao dịch UTC+7.

```json
[{"ID":"receipt-01","ServerID":"replace-with-server-id","Year":2026,"Cents":300000}]
```

Mỗi ID giao dịch là duy nhất trên tài khoản. Ghi hoàn tiền bằng một dòng
âm có ID mới trong năm gốc. Cents là số cent USD đủ điều kiện trước hoa hồng.
Studio từ chối dữ liệu trùng ID, sai server hoặc tổng năm âm. Bản này hiển thị
tổng năm, chưa tạo hóa đơn, thanh toán, chi trả hay xác thực quyền sở hữu
asset của người chơi. Chưa tích hợp hệ thống phát hành cho game client.

## Lời khai và quyền riêng tư

Studio lưu loại quyền tự khai, nội dung cam kết, ngôn ngữ, ID tài khoản,
thời gian UTC và SHA-256 trong hồ sơ asset. Ba lựa chọn là Public Domain
(phạm vi công cộng), My copyright (sở hữu bản quyền) và Resell Copyright
(có quyền phân phối và bán lại). Đây không phải chứng nhận quyền sở hữu.
Tài nguyên cũ thiếu lời khai không được gửi lên Neo. Tài nguyên không đánh
dấu Private cũng chưa được tự động phát hành. Xem [hướng dẫn của Cục Bản
quyền Mỹ về AI](https://www.copyright.gov/newsnet/2025/1060.html).

## Build trên Windows và kiểm thử C++

Chạy tại thư mục gốc với Go 1.26 và MinGW-w64, sau khi dừng bản đang chạy.

```powershell
g++ -std=c++17 -O2 -static -municode native/neo-upload.cpp -lwinhttp -o bin/neo-upload.exe
$hash = (Get-FileHash bin/neo-upload.exe -Algorithm SHA256).Hash.ToLowerInvariant()
go build -ldflags "-X main.uploaderDigest=$hash" -o bin/neo-creator.exe ./cmd/creator
g++ -std=c++17 -DNEO_LOOPBACK_TEST -O2 -static -municode native/neo-upload.cpp -lwinhttp -o bin/neo-upload-test.exe
$env:NEO_TEST_EXE = (Resolve-Path bin/neo-upload-test.exe).Path
go test -count=1 ./cmd/creator
go vet ./cmd/creator
```

Chỉ phân phối neo-creator.exe và neo-upload.exe cùng phiên bản. Bản test
chỉ kết nối HTTP tới 127.0.0.1. Bản chính dùng HTTPS và không theo chuyển
hướng. Mã băm gắn trong Studio phát hiện thay đổi tệp trợ giúp, không bảo
vệ được khi cả Studio hoặc máy chạy đã bị can thiệp.

## Gửi từng thành phần sang Neo

Đây là giao thức đề xuất đã kiểm thử cục bộ. Chỉ bật trên máy tin cậy,
một tài khoản. Đặt NEO_UPLOAD_ORIGIN là origin HTTPS của gateway Neo
không có đường dẫn hoặc dấu / cuối, NEO_UPLOAD_TOKEN là token ngắn hạn
giới hạn quyền upload của một tài khoản. Không đặt khóa gateway vào client.
Không lưu token trong Git. Chỉ khi cấu hình đích, nút gửi mới xuất hiện.
Lưu các thay đổi rồi bấm gửi riêng cho từng cấu hình hoặc asset. Thay đổi
quyền riêng tư cục bộ chưa thay đổi bản ở xa cho tới khi gửi lại thành công.
Chưa có chế độ đồng bộ tự động hay thu hồi các bản đã tải xuống.

Studio truyền JSON và token qua stdin cho C++ trên Windows. C++ dùng WinHTTP
gửi POST /v1/components, Content-Type application/json, Bearer token.
Máy chủ dùng chế độ gateway ở trên. Chỉ công khai POST /v1/components qua
gateway, chặn các đường dẫn giao diện nội bộ. Gateway phải xác minh token,
phạm vi, hạn dùng, giới hạn tốc độ và gắn lại hai header nội bộ. Endpoint
không nhận Origin của trình duyệt. Bản nhận lưu cấu hình và từng asset theo
tài khoản đã xác thực. Bản cập nhật phải có cùng server ID, ID nguồn, nội
dung và loại quyền. Kiểm tra lại SHA-256, điều kiện giá và lời khai tại đích.
Trả 201 khi tạo asset, 204 khi lưu cấu hình hoặc cập nhật. Đây là nơi lưu
trữ, không phải cơ chế đưa game vào hoạt động. Không có server thật được
cấu hình sẵn trong mã.
