import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Một CV IT không cần nhiều mục, chỉ cần đúng mục và đúng tên. Nhà '
      + 'tuyển dụng đọc lướt theo tiêu đề, và phần mềm lọc hồ sơ (ATS) cũng '
      + 'tìm chính những tiêu đề đó.'),
  ],
  sections: [
    {
      id: 'common-headings',
      heading: 'Những tiêu đề mà nhà tuyển dụng và ATS tìm',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Hãy dùng các tiêu đề quen thuộc dưới đây. Chọn cột theo ngôn '
              + 'ngữ của CV và đừng ghép cả hai.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Mười tiêu đề thường dùng',
          head: ['Tiếng Việt', 'Tiếng Anh', 'Nội dung'],
          rows: [
            [
              'Giới thiệu hoặc Tóm tắt',
              'Summary',
              'Hai, ba dòng: vai trò, số năm kinh nghiệm, thế mạnh',
            ],
            [
              'Mục tiêu nghề nghiệp',
              'Objective',
              'Chỉ dành cho fresher và thực tập sinh',
            ],
            [
              'Kinh nghiệm làm việc',
              'Experience',
              'Các công việc, mới nhất xếp trước',
            ],
            [
              'Dự án',
              'Projects',
              'Dự án cá nhân, open source hoặc đồ án tốt nghiệp',
            ],
            ['Kỹ năng', 'Skills', 'Tên công nghệ, viết chính xác'],
            ['Học vấn', 'Education', 'Bằng cấp và trường'],
            [
              'Chứng chỉ',
              'Certifications',
              'Chứng chỉ cloud, testing, security và quản lý dự án',
            ],
            ['Ngoại ngữ', 'Languages', 'Tiếng Anh, tiếng Nhật kèm điểm thi'],
            [
              'Giải thưởng',
              'Awards',
              'Khi có từ ba giải trở lên, hoặc một giải có tên quan trọng với '
              + 'vị trí ứng tuyển',
            ],
            [
              'Hoạt động',
              'Activities',
              'Câu lạc bộ, tình nguyện, chia sẻ tại sự kiện',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Hai dòng đầu của bảng là cùng một mục mở đầu. Người đã đi làm '
              + 'dùng Giới thiệu hoặc Tóm tắt, còn Mục tiêu nghề nghiệp chỉ '
              + 'dành cho fresher và thực tập sinh.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Bạn không cần đủ cả mười mục. Ví dụ, fresher có một, hai giải '
              + 'thưởng thì nên ghi ngay trong Học vấn thay vì mở riêng mục '
              + 'Giải thưởng.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trong trình chỉnh sửa của aboutme.vn, mỗi mục là một “phần”, '
              + 'và tiêu đề chính là tên phần, bạn sửa được. Giải thưởng và '
              + 'Hoạt động là phần tùy chỉnh: thêm một phần tùy chỉnh rồi '
              + 'đặt tên theo bảng.'),
          ],
        },
      ],
    },
    {
      id: 'section-order',
      heading: 'Một thứ tự dễ đọc',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('Với người đã đi làm, thứ tự dưới đây thường dễ đọc:')],
        },
        {
          kind: 'list',
          ordered: true,
          items: [
            [t('Giới thiệu hoặc Tóm tắt')],
            [t('Kinh nghiệm làm việc')],
            [t('Dự án')],
            [t('Kỹ năng')],
            [t('Học vấn')],
            [
              t('Các mục còn lại: Chứng chỉ, Ngoại ngữ, Giải thưởng, Hoạt '
                + 'động'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Fresher và thực tập sinh chưa có nhiều kinh nghiệm để đặt lên '
              + 'đầu, nên đưa Học vấn và Dự án lên ngay sau Mục tiêu nghề '
              + 'nghiệp. Xem thêm bài '),
            a('CV đầu tiên khi chưa có kinh nghiệm', '/guide/first-resume'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trong mục Kinh nghiệm làm việc, công việc mới nhất luôn xếp '
              + 'trước.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trong trình chỉnh sửa của aboutme.vn, bạn chuyển một phần lên '
              + 'hoặc xuống lúc nào cũng được, nên cứ viết nội dung trước '
              + 'rồi sắp xếp sau.'),
          ],
        },
      ],
    },
    {
      id: 'contact-header',
      heading: 'Thông tin liên hệ không phải là một mục',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Họ tên, dòng tiêu đề (headline), email, số điện thoại, thành '
              + 'phố, GitHub, LinkedIn và trang web nằm ở phần đầu trang, ngay '
              + 'dưới tên bạn, chứ không thành một mục có tiêu đề riêng. '
              + 'Trong trình chỉnh sửa của aboutme.vn, bạn nhập chúng ở phần '
              + 'Thông tin cá nhân.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Nguyễn Văn A\n'
            + 'Backend Developer · Go, PostgreSQL, Kafka\n'
            + 'nguyenvana@example.com · +84 90 000 0123 · Cầu Giấy, Hà Nội\n'
            + 'https://example.com/nguyenvana',
          note: [
            t('Dòng tiêu đề gồm chức danh và ba, bốn kỹ năng chính. Liên hệ '
              + 'gọn trong một dòng.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('Địa điểm:'),
              t(' chỉ nên ghi quận hoặc thành phố, ví dụ '),
              c('Cầu Giấy, Hà Nội'),
              t('. Địa chỉ nhà đầy đủ không giúp gì cho người đọc mà lại làm '
                + 'lộ nơi ở của bạn.'),
            ],
            [
              b('Số điện thoại:'),
              t(' chỉ gồm chữ số, dấu cách và dấu '),
              c('+'),
              t(', để người đọc bấm vào là gọi được.'),
            ],
            [
              b('GitHub:'),
              t(' chỉ nên gắn khi các repository được ghim cho thấy việc '
                + 'thật bạn đã làm.'),
            ],
            [
              b('Blog cá nhân hoặc slide thuyết trình:'),
              t(' gắn ở loại Trang web.'),
            ],
            [b('Facebook:'), t(' không đưa vào CV.')],
          ],
        },
      ],
    },
    {
      id: 'leave-out',
      heading: 'Những thông tin nên bỏ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('Luôn bỏ bốn thông tin sau, dù bạn nộp ở đâu:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Giới tính')],
            [t('Tình trạng hôn nhân')],
            [t('Quê quán')],
            [t('Số CCCD')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('Ảnh và năm sinh thì tùy nơi bạn nộp:')],
        },
        {
          kind: 'table',
          caption: 'Ảnh và năm sinh theo nơi nhận hồ sơ',
          head: ['Nơi nhận', 'Ảnh và năm sinh'],
          rows: [
            [
              'Công ty product, công ty nước ngoài, hoặc mọi CV tiếng Anh',
              'Bỏ cả hai',
            ],
            [
              'Công ty trong nước, SME, ngân hàng, cơ quan nhà nước',
              'Có thể cần ảnh chân dung đơn giản và năm sinh',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Ở nhóm thứ hai, CV thiếu ảnh và năm sinh có thể bị xem là '
              + 'chưa đầy đủ.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('aboutme.vn không có ô ngày sinh. Nếu cần, hãy thêm một dòng '
              + 'liên hệ loại Tùy chỉnh và đặt nhãn '),
            c('Năm sinh'),
            t('. Ảnh cũng là tùy chọn: bạn tải lên hoặc xóa đi lúc nào cũng '
              + 'được.'),
          ],
        },
      ],
    },
    {
      id: 'heading-examples',
      heading: 'Tiêu đề chuẩn và tiêu đề tự đặt',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Tiêu đề không phải chỗ để sáng tạo. Tiêu đề tự đặt hoặc có '
              + 'trang trí làm người đọc chậm lại và có thể khiến ATS không '
              + 'tìm thấy mục đó.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Kinh nghiệm làm việc\n'
            + 'Experience\n'
            + 'Kỹ năng',
          note: [t('Đúng những chữ mà người đọc và ATS tìm.')],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Hành trình sự nghiệp của tôi\n'
            + 'My Journey\n'
            + '★ KINH NGHIỆM ★',
          note: [
            t('Hai tiêu đề đầu là tự đặt, người đọc phải đoán bên dưới là '
              + 'gì. Tiêu đề thứ ba thêm ký hiệu trang trí và viết hoa toàn '
              + 'bộ.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Muốn xem các mục này trên một trang CV hoàn chỉnh, hãy mở một '
              + 'mẫu có CV mẫu trong '),
            a('thư viện mẫu', '/templates'),
            t('. CV mẫu có bản tiếng Việt và bản tiếng Anh, và tab '),
            b('ATS đọc được gì'),
            t(' cho thấy phần chữ mà phần mềm lọc hồ sơ đọc, theo đúng thứ '
              + 'tự. Xem thêm bài '),
            a('ATS đọc được gì trong CV của bạn?', '/guide/ats-basics'),
            t('.'),
          ],
        },
      ],
    },
  ],
  actions: [{ label: 'Xem các mẫu CV', to: '/templates' }],
  sources: [],
};

export default article;
