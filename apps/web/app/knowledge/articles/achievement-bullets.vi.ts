import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Một gạch đầu dòng tốt cho người đọc biết bạn đã làm ra được gì, chứ '
      + 'không chỉ bạn được giao việc gì. Bài này đưa ra một công thức chung '
      + 'cho mọi gạch đầu dòng, kèm mẫu câu tiếng Việt, tiếng Anh và những '
      + 'câu nên tránh.'),
  ],
  sections: [
    {
      id: 'bullet-shape',
      heading: 'Công thức của một gạch đầu dòng',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Mỗi gạch đầu dòng nói về một thành quả, theo công thức: '),
            b('động từ + phạm vi + công nghệ + kết quả'),
            t('. Động từ cho biết bạn làm gì. Phạm vi là hệ thống hay tính '
              + 'năng bạn làm. Công nghệ là thứ bạn dùng. Kết quả là điều '
              + 'thay đổi sau đó.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Tham gia phát triển tính năng thanh toán.',
          note: [t('Không rõ bạn làm phần nào, dùng gì và kết quả ra sao.')],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Xây dựng API hoàn tiền bằng Go và PostgreSQL, xử lý khoảng '
            + '2.000 giao dịch hoàn tiền mỗi tháng.',
          note: [
            t('Số liệu ở đây chỉ để minh họa. Trong CV của bạn, chỉ ghi con '
              + 'số có thật.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Bắt đầu bằng động từ. Không dùng '),
              c('tôi'),
              t(', '),
              c('em'),
              t(' hay '),
              c('I'),
              t(' làm chủ ngữ.'),
            ],
            [
              t('Thêm con số vào kết quả khi con số đó có thật và bạn được '
                + 'phép chia sẻ.'),
            ],
            [
              t('Mỗi công việc giữ ba đến năm gạch đầu dòng, mỗi gạch một '
                + 'đến hai dòng.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Công thức này cũng dùng được cho mục Dự án. Trên aboutme.vn, '
              + 'bạn viết mỗi dự án một lần trong '),
            a('thư viện dự án', '/app/projects'),
            t(', rồi chọn CV nào hiển thị dự án đó.'),
          ],
        },
      ],
    },
    {
      id: 'vietnamese-patterns',
      heading: 'Mẫu câu tiếng Việt',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Năm mẫu dưới đây dùng được cho phần lớn gạch đầu dòng trong '
              + 'CV tiếng Việt. Câu viết bằng tiếng Việt, còn tên công nghệ '
              + 'và những từ quen dùng như '),
            c('microservices'),
            t(', '),
            c('pipeline'),
            t(', '),
            c('release'),
            t(' thì giữ nguyên tiếng Anh. Xem thêm bài '),
            a(
              'Giữ thuật ngữ tiếng Anh trong CV tiếng Việt',
              '/guide/english-terms',
            ),
            t('.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Năm mẫu câu và ví dụ',
          head: ['Dùng khi', 'Mẫu câu', 'Ví dụ'],
          rows: [
            [
              'Nêu quy mô hệ thống',
              '<Động từ> <hệ thống> bằng <công nghệ>, <quy mô>',
              'Thiết kế và triển khai microservices bằng Go, xử lý 5 triệu '
              + 'request/ngày.',
            ],
            [
              'Một chỉ số giảm',
              '<Động từ> ..., giảm <chỉ số> từ A xuống B',
              'Tối ưu truy vấn PostgreSQL, giảm p99 latency từ 800 ms xuống '
              + '120 ms.',
            ],
            [
              'Một chỉ số tăng, hoặc thời gian ngắn lại',
              '<Động từ> ..., tăng/rút ngắn <chỉ số> X%',
              'Xây dựng pipeline CI/CD với GitHub Actions, rút ngắn thời gian '
              + 'release từ 2 giờ còn 15 phút.',
            ],
            [
              'Dẫn dắt một nhóm',
              'Dẫn dắt nhóm N người <làm gì>, <kết quả>',
              'Dẫn dắt nhóm 4 người chuyển hệ thống thanh toán lên '
              + 'Kubernetes, không gây downtime.',
            ],
            [
              'Kèm người mới',
              'Kèm cặp N <ai>; <kết quả>',
              'Kèm cặp 3 fresher; cả 3 làm việc độc lập được sau 2 tháng.',
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Viết unit test cho module giỏ hàng bằng Jest, nâng test '
            + 'coverage từ 45% lên 80%.',
          note: [
            t('Một ví dụ ở quy mô thực tập sinh. Câu vẫn đủ động từ, phạm '
              + 'vi, công nghệ và kết quả.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Số trong CV tiếng Việt viết theo kiểu Việt Nam: '),
            c('10.000'),
            t(' cho mười nghìn và '),
            c('1,9 giây'),
            t(' cho số thập phân. CV tiếng Anh viết '),
            c('10,000'),
            t(' và '),
            c('1.9 s'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'english-patterns',
      heading: 'Mẫu câu tiếng Anh',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Viết CV tiếng Anh thì công thức vẫn vậy. Dùng thì quá khứ cho '
              + 'công việc cũ và thì hiện tại cho công việc đang làm: '),
            c('Built'),
            t(', '),
            c('Maintained'),
            t(' cho việc đã qua, '),
            c('Build'),
            t(', '),
            c('Maintain'),
            t(' cho việc hiện tại. Vẫn bắt đầu bằng động từ và không có '),
            c('I'),
            t('.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Designed and deployed Go microservices handling 5 million '
                + 'requests a day.'),
            ],
            [
              t('Cut p99 latency from 800 ms to 120 ms by rewriting '
                + 'PostgreSQL queries.'),
            ],
            [
              t('Built a GitHub Actions CI/CD pipeline that took releases '
                + 'from 2 hours to 15 minutes.'),
            ],
            [
              t('Led a team of 4 moving the payment system to Kubernetes '
                + 'with zero downtime.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Đừng dịch từng chữ từ bản tiếng Việt. Hãy viết lại câu bằng '
              + 'tiếng Anh, giữ nguyên sự việc và con số. Nên gửi bản nào thì '
              + 'xem bài “'),
            a(
              'CV tiếng Việt hay tiếng Anh: chọn thế nào?',
              '/guide/resume-language',
            ),
            t('”.'),
          ],
        },
      ],
    },
    {
      id: 'weak-bullets',
      heading: 'Năm câu yếu và lý do',
      blocks: [
        {
          kind: 'table',
          caption: 'Những câu nên tránh',
          head: ['Câu yếu', 'Vì sao yếu'],
          rows: [
            [
              'Tham gia phát triển dự án.',
              'Không có hệ thống, không có vai trò, không có kết quả.',
            ],
            [
              'Responsible for backend development.',
              'Đây là nhiệm vụ được giao, chưa phải thành quả.',
            ],
            [
              'Làm việc với nhiều công nghệ mới.',
              'Không nêu tên thứ gì để người đọc tìm được.',
            ],
            [
              'Tăng hiệu suất hệ thống 300%.',
              'Không có mốc so sánh, đọc giống số bịa.',
            ],
            [
              'Sử dụng Java, Spring, MySQL, Redis, Kafka, AWS.',
              'Một danh sách kỹ năng nằm lạc trong phần kinh nghiệm.',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Cách sửa lần nào cũng giống nhau: thêm phần còn thiếu trong '
              + 'công thức. Nếu chưa nhớ ra kết quả, hãy tự hỏi trước và sau '
              + 'khi bạn làm thì cái gì khác đi.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Tăng hiệu suất hệ thống 300%.',
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Thêm cache Redis cho API danh mục sản phẩm, giảm thời gian '
            + 'phản hồi trung bình từ 600 ms xuống 150 ms.',
          note: [
            t('Có mốc trước và sau, nên người đọc hiểu con số đo cái gì. Chỉ '
              + 'viết như vậy khi bạn đã đo thật.'),
          ],
        },
      ],
    },
    {
      id: 'confidential-numbers',
      heading: 'Khi số liệu không được tiết lộ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Nhiều con số là của công ty và bạn không được phép công bố. '
              + 'Khi đó, hãy dùng một khoảng hoặc một mức thay đổi tương đối '
              + 'mà bạn giải thích được khi phỏng vấn.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [c('hơn 1 triệu người dùng')],
            [c('giảm khoảng 40% chi phí AWS')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Không có con số nào thì vẫn viết được kết quả bằng lời, chẳng '
              + 'hạn '),
            c('không gây downtime'),
            t(' hay '),
            c('cả 3 làm việc độc lập được sau 2 tháng'),
            t('.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Đừng bao giờ bịa số. Chỉ ghi con số mà bạn nói được nó đến từ '
              + 'đâu.'),
          ],
        },
      ],
    },
    {
      id: 'outsourcing-freelance',
      heading: 'Làm outsourcing và freelance',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Nếu bạn làm ở công ty outsourcing và đã qua nhiều dự án của '
              + 'khách hàng, vẫn chỉ viết '),
            b('một mục cho công ty bạn làm việc'),
            t('. Mỗi dự án là một gạch đầu dòng, có lĩnh vực, thị trường, '
              + 'thời gian và kết quả. Gọi khách hàng theo lĩnh vực và thị '
              + 'trường, không ghi tên.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Dự án ngân hàng số cho khách hàng Nhật Bản (8 tháng): phát '
            + 'triển 12 màn hình mở tài khoản bằng React, qua UAT không có '
            + 'lỗi nghiêm trọng.',
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Logistics platform for a US client (1 year): built the '
            + 'shipment tracking API in Java and Spring Boot, serving about '
            + '30,000 shipments a day.',
        },
        {
          kind: 'paragraph',
          runs: [
            t('Tách mỗi khách hàng thành một mục riêng thì dễ bị đọc thành '
              + 'nhảy việc.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Việc freelance cũng gom vào một mục, ô công ty ghi '),
            c('Freelance'),
            t(' hoặc '),
            c('Tự do'),
            t('. Mỗi hợp đồng là một gạch đầu dòng cùng dạng:'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Xây dựng hệ thống đặt lịch cho một phòng khám tư nhân (3 '
            + 'tháng) bằng Laravel và MySQL, thay cho sổ ghi lịch hẹn bằng '
            + 'tay.',
        },
      ],
    },
  ],
  actions: [
    { label: 'Tạo CV của bạn', to: '/app/resumes' },
    { label: 'Viết dự án một lần', to: '/app/projects' },
  ],
  sources: [],
};

export default article;
