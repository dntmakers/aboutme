import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Sáu tháng nữa, bạn sẽ không còn nhớ latency trước và sau khi tối ưu '
      + 'là bao nhiêu, cũng không nhớ mình đã đọc xong chương nào về '
      + 'PostgreSQL. Vài dòng ghi lại ngay hôm đó giữ những chi tiết ấy cho '
      + 'lúc bạn viết CV. Nhật ký trên aboutme.vn là chỗ để ghi, và chỉ mình '
      + 'bạn đọc được.'),
  ],
  sections: [
    {
      id: 'why',
      heading: 'Vì sao nên ghi lại',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Một bullet tốt trong CV cần phạm vi, công nghệ và kết quả. '
              + 'Cả ba đều là chi tiết, mà chi tiết thì phai rất nhanh. Đến '
              + 'lúc ngồi viết CV, thứ còn lại trong đầu thường chỉ là “hồi '
              + 'đó có làm phần thanh toán”.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Con số trong CV phải có thật. Nếu không ghi lại lúc việc '
              + 'vừa xong, về sau bạn chỉ còn hai lựa chọn: bỏ con số đi, '
              + 'hoặc đoán. Đừng bao giờ đoán.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            '12/11/2026 · Công việc\nTối ưu truy vấn danh sách đơn hàng\n'
            + 'Thêm index cho cột trạng thái và ngày tạo. p99 của API danh '
            + 'sách đơn giảm từ 800 ms xuống 120 ms, đo trên staging với 2 '
            + 'triệu dòng.\nPostgreSQL',
          note: [
            t('Ghi ngay hôm đó, nên con số và cách đo vẫn còn chính xác.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Vài tháng sau, mục này thành một bullet trong CV: '),
            c('Tối ưu truy vấn PostgreSQL, giảm p99 latency từ 800 ms '
              + 'xuống 120 ms.'),
          ],
        },
      ],
    },
    {
      id: 'what-to-write',
      heading: 'Ghi những gì',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Mỗi mục nhật ký thuộc một trong năm loại. Loại chỉ là nhãn '
              + 'để bạn lọc lại sau này; aboutme.vn không kiểm tra điều bạn '
              + 'viết trong mục.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Năm loại mục trong Nhật ký',
          head: ['Loại', 'Dùng cho', 'Ví dụ tiêu đề'],
          rows: [
            [
              'Học',
              'Một khóa học, một cuốn sách, một khái niệm',
              'Học xong phần index trong PostgreSQL',
            ],
            [
              'Công việc',
              'Việc bạn làm ở công ty',
              'Viết lại job gửi email, hết gửi trùng',
            ],
            [
              'Dự án',
              'Tiến độ của dự án cá nhân, dự án ở trường hoặc open source',
              'Thêm chức năng hủy lịch cho app đặt sân',
            ],
            [
              'Thành tích',
              'Giải thưởng, chứng chỉ, thăng chức, buổi chia sẻ',
              'Giải Nhì cuộc thi lập trình sinh viên cấp trường',
            ],
            [
              'Ghi chú',
              'Mọi thứ còn lại',
              'Câu hỏi phỏng vấn về transaction chưa trả lời được',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Việc nhỏ cũng đáng ghi: một bug mất cả buổi mới tìm ra, một '
              + 'pull request được merge, một buổi trình bày trong nhóm. Bạn '
              + 'chưa cần biết mục nào sau này sẽ vào CV.'),
          ],
        },
      ],
    },
    {
      id: 'habit',
      heading: 'Thói quen hai phút',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Cuối ngày, hoặc ngay khi xong một việc, mở '),
            a('Nhật ký', '/app/tracks'),
            t(', bấm “Thêm mục” và điền bốn thứ:'),
          ],
        },
        {
          kind: 'list',
          ordered: true,
          items: [
            [b('Ngày.'), t(' Mặc định là hôm nay.')],
            [b('Tiêu đề.'), t(' Một dòng nói bạn đã làm hoặc học gì.')],
            [
              b('Hai dòng nội dung.'),
              t(' Làm gì, ra kết quả gì, đo bằng cách nào. Nội dung là văn '
                + 'bản thuần, xuống dòng được giữ nguyên.'),
            ],
            [
              b('Công nghệ.'),
              t(' Viết đúng tên như chính dự án đó viết, ví dụ '),
              c('PostgreSQL'),
              t(', '),
              c('Spring Boot'),
              t(', để sau này chuyển sang dự án không phải sửa.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nếu có link liên quan, như một pull request hay bài viết '
              + 'bạn đã đọc, hãy thêm vào mục; link phải bắt đầu bằng '),
            c('https://'),
            t('. Bạn cũng có thể gắn mục với một dự án đã có trong thư viện.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nhật ký xếp các mục theo tháng, mới nhất ở trên. Khi cần '
              + 'tìm lại, bạn lọc theo loại, công nghệ, dự án, hoặc gõ vào ô '
              + 'tìm kiếm. Ô tìm kiếm so khớp đúng chuỗi bạn gõ, có phân '
              + 'biệt dấu.'),
          ],
        },
      ],
    },
    {
      id: 'to-project',
      heading: 'Từ nhật ký tới dự án',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Khi vài mục đã gom lại thành một việc đáng kể, bạn đưa '
              + 'chúng vào thư viện dự án. Có hai cách, đều nằm trong menu '
              + 'của từng mục, và chỉ chạy khi chính bạn chọn. Không có gì '
              + 'tự chép sang.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('Tạo dự án từ mục này.'),
              t(' Hộp thoại điền sẵn tên dự án từ tiêu đề, công nghệ của '
                + 'mục, và nội dung mục làm mô tả. Bạn sửa được tất cả trước '
                + 'khi tạo, và chọn link nào của mục làm link mã nguồn hay '
                + 'link demo. Dự án mới chưa hiển thị trên CV nào.'),
            ],
            [
              b('Thêm vào dự án.'),
              t(' Bạn chọn một dự án có sẵn. Mặc định thao tác này chỉ gắn '
                + 'mục với dự án. Nếu muốn, bạn chọn thêm để bổ sung những '
                + 'công nghệ dự án còn thiếu, hoặc nối nội dung mục vào cuối '
                + 'phần mô tả.'),
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Nếu dự án đang hiển thị trên CV công khai, phần bạn thêm '
              + 'vào sẽ hiện ngay trên trang dự án. Hộp thoại báo trước điều '
              + 'này, kèm số CV công khai đang hiển thị dự án.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Mục nhật ký không bao giờ đi thẳng vào CV. Đường đi là mục '
              + 'nhật ký, tới dự án, rồi tới CV: bạn chọn CV nào hiển thị dự '
              + 'án ở trang Dự án, như bài '),
            a('Biến dự án thành bằng chứng', '/guide/projects-as-proof'),
            t(' mô tả. Link trong nhật ký cũng không phải bằng chứng. '
              + 'aboutme.vn không kiểm tra chúng, và nhãn xác nhận trên '
              + 'trang dự án chỉ đến từ bằng chứng GitHub.'),
          ],
        },
      ],
    },
    {
      id: 'private',
      heading: 'Riêng tư ngay từ thiết kế',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Nhật ký được lưu trong tài khoản của bạn và chỉ bạn xem '
              + 'được. Nó không có trang công khai, không có link chia sẻ, '
              + 'và không bao giờ hiện trên CV hay trang Cộng đồng. Vì vậy '
              + 'bạn cứ ghi cả những việc còn dang dở.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Trợ lý AI bạn đã kết nối không đọc được nhật ký, trừ khi '
                + 'bạn cấp cho nó quyền đọc nhật ký. Có quyền đó, trợ lý đọc '
                + 'được mọi mục, và nội dung nó đọc sẽ được gửi tới nhà cung '
                + 'cấp của trợ lý.'),
            ],
            [
              t('Quyền ghi là một quyền riêng. Mục do trợ lý viết được lưu '
                + 'ngay và mang nhãn “Trợ lý viết”.'),
            ],
            [
              t('Mục bạn xóa bị xóa ngay và không khôi phục được; bản sao '
                + 'lưu của hệ thống hết hạn sau 30 ngày.'),
            ],
            [
              t('Nhật ký có trong tệp xuất dữ liệu của bạn và bị xóa cùng '
                + 'tài khoản.'),
            ],
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Mở Nhật ký của bạn', to: '/app/tracks' },
  ],
  sources: [],
};

export default article;
