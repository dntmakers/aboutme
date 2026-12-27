import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Chưa đi làm không có nghĩa là CV phải trống. Dự án, đồ án tốt '
      + 'nghiệp, kỳ thực tập và giải thưởng đều đưa vào CV được, miễn là bạn '
      + 'viết rõ mình đã làm gì và kết quả ra sao. Bài này đi qua một CV '
      + 'fresher từ trên xuống dưới, từng mục một.'),
  ],
  sections: [
    {
      id: 'instead-of-experience',
      heading: 'Lấy gì thay cho kinh nghiệm',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('CV đầu tiên không cần số năm đi làm. Nó cần những việc bạn '
              + 'đã tự tay làm, những việc mà người đọc có thể hỏi lại bạn '
              + 'trong buổi phỏng vấn.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Thứ bạn đã có và chỗ đặt nó trong CV',
          head: ['Bạn có', 'Đặt ở mục', 'Cần ghi rõ'],
          rows: [
            [
              'Dự án cá nhân, dự án môn học, đóng góp open source',
              'Dự án',
              'Phạm vi, công nghệ, kết quả, liên kết',
            ],
            [
              'Đồ án tốt nghiệp',
              'Học vấn, thành một gạch đầu dòng; chuyển sang Dự án khi có '
              + 'liên kết repository',
              'Đề tài, phần bạn làm, điểm nếu có',
            ],
            [
              'Kỳ thực tập',
              'Kinh nghiệm làm việc',
              'Thứ bạn làm ra trong kỳ thực tập, không chỉ tên công ty',
            ],
            [
              'Giải thưởng, học bổng',
              'Học vấn, một hoặc hai gạch đầu dòng',
              'Hạng giải và quy mô cuộc thi',
            ],
            [
              'Câu lạc bộ, tình nguyện, buổi chia sẻ',
              'Hoạt động',
              'Tên hoạt động và việc bạn làm',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nếu chưa có thứ nào trong bảng, đừng bịa ra. Hãy làm cho '
              + 'xong một dự án nhỏ rồi viết về nó: một dự án làm thật vẫn '
              + 'hơn một dòng không ai kiểm tra được.'),
          ],
        },
      ],
    },
    {
      id: 'objective',
      heading: 'Mục tiêu nghề nghiệp trong hai dòng',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Mục '),
            b('Mục tiêu nghề nghiệp'),
            t(' chỉ dành cho fresher và thực tập sinh; người đã đi làm '
              + 'thay nó bằng mục Giới thiệu. Hai dòng là đủ, trả lời ba câu '
              + 'hỏi: bạn ứng tuyển vị trí nào, bạn dùng stack gì, và bạn '
              + 'muốn làm việc gì.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Fresher Java Developer, đã làm hai dự án web bằng Spring Boot '
            + 'và PostgreSQL trong thời gian học. Muốn làm backend trong một '
            + 'nhóm sản phẩm, bắt đầu từ viết REST API và unit test.',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text:
            'Em là sinh viên mới ra trường, đam mê công nghệ, ham học hỏi, '
            + 'mong muốn được làm việc trong môi trường năng động.',
          note: [
            t('Dùng đại từ “em”, không nêu vị trí, và không có gì để người '
              + 'đọc kiểm tra.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Dòng tiêu đề ngay dưới tên cũng viết theo cách đó: chức '
              + 'danh kèm ba, bốn kỹ năng chính, ví dụ '),
            c('Fresher Java Developer · Spring Boot'),
            t('. Ở CV tiếng Anh, '),
            c('Fresher'),
            t(' viết thành '),
            c('Entry-level'),
            t(', không viết thành '),
            c('Junior'),
            t(': khác cấp bậc là khác lời khẳng định về bản thân.'),
          ],
        },
      ],
    },
    {
      id: 'education',
      heading: 'Đưa học vấn lên trước',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Khi chưa có công việc nào, Học vấn là mục bạn có nhiều thứ '
              + 'để viết nhất. Hãy đặt nó ngay sau Mục tiêu nghề nghiệp, rồi '
              + 'mới tới Dự án.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Bằng cấp và trường là hai ô riêng. Bằng cấp ghi loại bằng '
                + 'rồi tới ngành: '),
              c('Kỹ sư Công nghệ Thông tin'),
              t(', '),
              c('Cử nhân Khoa học Máy tính'),
              t('.'),
            ],
            [
              t('GPA luôn đi kèm thang điểm: '),
              c('GPA 3,4/4'),
              t(' hoặc '),
              c('GPA 8,2/10'),
              t('. Nên ghi khi trường xếp kết quả của bạn từ loại Khá trở '
                + 'lên. Ở CV tiếng Anh, ghi con số, đừng dịch tên xếp loại.'),
            ],
            [
              t('GPA không cần giữ mãi. Sau khoảng hai năm đi làm, bạn nên '
                + 'bỏ nó khi ứng tuyển công ty product hoặc công ty nước '
                + 'ngoài. Với ngân hàng hay cơ quan nhà nước thì nên giữ, vì '
                + 'những nơi này thường vẫn hỏi.'),
            ],
            [
              t('Giữ một hoặc hai giải thưởng thành gạch đầu dòng ngay cạnh '
                + 'GPA, ghi rõ hạng và quy mô: '),
              c('Giải Nhì cuộc thi lập trình sinh viên cấp trường'),
              t('. Học bổng nhận nhiều kỳ tính là một giải, kèm số học kỳ. '
                + 'Dự án không phải giải thưởng.'),
            ],
            [
              t('Đồ án tốt nghiệp chưa có liên kết có thể là một gạch đầu dòng '
                + 'ở đây, kèm điểm nếu có: '),
              c('Đồ án tốt nghiệp (9,2/10): ...'),
              t('.'),
            ],
            [
              t('Một khóa bootcamp lập trình là một mục Học vấn riêng: tên '
                + 'chương trình ở ô bằng cấp, đơn vị đào tạo ở ô trường.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Mục Giải thưởng riêng chỉ nên lập khi bạn có từ ba giải '
              + 'khác nhau trở lên, hoặc có một giải mà tên của nó có trọng '
              + 'lượng với vị trí ứng tuyển, như giải Olympic lập trình cấp '
              + 'quốc gia hay thứ hạng ICPC khu vực. Đã đưa sang mục riêng '
              + 'thì không lặp lại ở Học vấn.'),
          ],
        },
      ],
    },
    {
      id: 'projects',
      heading: 'Dự án gánh cả trang CV',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Với fresher, mục Dự án làm thay việc của mục Kinh nghiệm. Mỗi '
              + 'dự án cần đủ ba thứ: phạm vi (hệ thống gì, bạn làm phần nào), '
              + 'công nghệ, và kết quả. Mỗi gạch đầu dòng mở đầu bằng động từ, '
              + 'không lấy “tôi” hay “em” làm chủ ngữ.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Xây dựng REST API đặt sân cầu lông bằng Spring Boot và '
            + 'PostgreSQL trong nhóm 4 người: 14 endpoint, có unit test cho '
            + 'phần đặt và hủy lịch.',
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Tối ưu truy vấn danh sách sân, giảm thời gian phản hồi từ 900 '
            + 'ms xuống 150 ms khi thử với 10.000 lượt đặt.',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Tham gia phát triển dự án.',
          note: [t('Không nói hệ thống gì, bạn làm phần nào, kết quả ra sao.')],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Sử dụng Java, Spring, MySQL, Redis, Kafka, AWS.',
          note: [
            t('Đây là danh sách kỹ năng nằm nhầm chỗ, không phải việc bạn '
              + 'đã làm.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Chỉ ghi con số khi nó có thật và bạn giải thích được nó '
              + 'trong buổi phỏng vấn. Chưa có số đo thì tả phạm vi: bao '
              + 'nhiêu màn hình, bao nhiêu endpoint, nhóm mấy người. Không '
              + 'bao giờ bịa số.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Dự án có liên kết repository thì đặt ở mục Dự án, không ghi lặp '
              + 'trong Học vấn. Cách viết một dự án để người đọc kiểm tra '
              + 'được, và cách gắn bằng chứng từ GitHub, có trong bài '),
            a('Biến dự án thành bằng chứng', '/guide/projects-as-proof'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'skills',
      heading: 'Kỹ năng bạn bảo vệ được',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Chỉ ghi những gì bạn sẵn sàng bị hỏi sâu. Với fresher, một '
              + 'stack chính cùng Git và SQL là đủ. Tổng cộng sáu đến mười '
              + 'tên, viết đúng như chính dự án đó viết: '),
            c('Node.js'),
            t(' chứ không phải '),
            c('NodeJS'),
            t(', '),
            c('PostgreSQL'),
            t(' chứ không phải '),
            c('Postgre'),
            t(', '),
            c('JavaScript'),
            t(' chứ không phải '),
            c('Javascript'),
            t('.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Java, Spring Boot, PostgreSQL, Git, Docker, REST API',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text:
            'Backend (Go/Java/Node...), Database các loại, Kỹ năng làm việc '
            + 'nhóm',
          note: [
            t('Gộp nhiều thứ vào một dòng nên không còn tên nào tìm kiếm '
              + 'được; kỹ năng mềm không thuộc danh sách kỹ thuật.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nếu mẫu CV có thanh cấp độ kỹ năng, nên đặt từ 1 (mới dùng '
              + 'trong một dự án) đến 5 (dùng hằng ngày, kèm được người khác), '
              + 'hoặc để trống thay vì đoán. Những tên quan trọng nên xuất '
              + 'hiện lại trong gạch đầu dòng của dự án, nơi chúng cho thấy '
              + 'bạn đã dùng thật. Lý do nằm trong bài '),
            a('ATS đọc được gì trong CV của bạn?', '/guide/ats-basics'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'certificates',
      heading: 'Chứng chỉ lấp chỗ trống, và lúc nên bỏ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Khi chưa có công việc nào, một chứng chỉ online khớp với '
              + 'stack bạn ứng tuyển lấp được chỗ trống đó. Chứng nhận hoàn '
              + 'thành khóa học online thường nhẹ ký hơn một kỳ thi có giám '
              + 'sát, nên chỉ ghi cái nào thật sự bù cho phần còn thiếu, '
              + 'đừng liệt kê hết.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Ghi tên tiếng Anh chính thức của chứng chỉ, kể cả trong '
                + 'CV tiếng Việt, ví dụ '),
              c('ISTQB Certified Tester Foundation Level'),
              t('.'),
            ],
            [t('Ghi đơn vị cấp và tháng nhận.')],
            [
              t('Khi đã có một công việc hoặc một dự án mạnh hơn thay thế, '
                + 'hãy bỏ chứng chỉ online đó đi.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Điểm ngoại ngữ thuộc mục Ngoại ngữ, ghi bài thi và điểm '
              + 'ngay trong tên, ví dụ '),
            c('Tiếng Anh (TOEIC 750)'),
            t('. Chi tiết có trong bài '),
            a(
              'Ngày tháng, học vấn, ngoại ngữ và chứng chỉ',
              '/guide/entry-details',
            ),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'checklist',
      heading: 'Một trang, đọc lại trước khi gửi',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('CV fresher nên gọn trong một trang A4. Trước khi gửi, đọc '
              + 'lại theo danh sách này:'),
          ],
        },
        {
          kind: 'list',
          ordered: true,
          items: [
            [
              t('Cả CV viết bằng một ngôn ngữ, khớp với ngôn ngữ của tin '
                + 'tuyển dụng. Xem bài '),
              a(
                'CV tiếng Việt hay tiếng Anh: chọn thế nào?',
                '/guide/resume-language',
              ),
              t('.'),
            ],
            [
              t('Tiêu đề mục là những tên quen thuộc: Mục tiêu nghề '
                + 'nghiệp, Học vấn, Dự án, Kỹ năng, Chứng chỉ, Ngoại ngữ, '
                + 'Hoạt động.'),
            ],
            [
              t('Mỗi dự án có phạm vi, công nghệ và kết quả. Không còn '
                + 'dòng nào kiểu “Tham gia phát triển dự án”.'),
            ],
            [t('Mọi con số đều có thật và bạn giải thích được.')],
            [
              t('GPA có thang điểm. Ngày tháng nhập vào ô ngày chứ không '
                + 'gõ vào phần mô tả; CV tiếng Việt dùng dạng '),
              c('MM/YYYY'),
              t(', ví dụ '),
              c('06/2026'),
              t('.'),
            ],
            [t('Kỹ năng là sáu đến mười tên, viết đúng chính tả.')],
            [
              t('Phần liên hệ có email, số điện thoại, quận hoặc thành '
                + 'phố. Chỉ để liên kết GitHub khi các repository ghim ở đó là '
                + 'việc bạn làm thật. Không ghi giới tính, tình trạng hôn '
                + 'nhân, quê quán, số CCCD, và không để Facebook.'),
            ],
            [t('Tiếng Việt viết đủ dấu.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Mẫu Fresher/Intern ở trang '),
            a('Thư viện', '/templates?role=fresher'),
            t(' có sẵn ví dụ về học bổng, đồ án tốt nghiệp và giải thưởng '
              + 'viết thành gạch đầu dòng trong mục Học vấn.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Bắt đầu từ mẫu cho fresher', to: '/templates?role=fresher' },
  ],
  sources: [],
};

export default article;
