import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Developer Việt Nam đọc và nói về công nghệ bằng tiếng Anh. Vì vậy CV '
      + 'tiếng Việt nên giữ câu tiếng Việt và giữ thuật ngữ tiếng Anh, thay '
      + 'vì dịch hết hoặc chêm tiếng Anh tùy tiện.'),
  ],
  sections: [
    {
      id: 'why-not-translate',
      heading: 'Vì sao không nên dịch hết thuật ngữ',
      blocks: [
        { kind: 'paragraph', runs: [t('Cùng một việc, ba cách viết:')] },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Xây dựng REST API cho hệ thống đặt vé bằng Node.js và '
            + 'PostgreSQL, phục vụ 20.000 request/ngày.',
          note: [
            t('Câu tiếng Việt, thuật ngữ tiếng Anh. Có hệ thống, công nghệ '
              + 'và quy mô.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Xây dựng giao diện lập trình ứng dụng kiểu REST cho hệ thống '
            + 'đặt vé bằng Node.js và PostgreSQL, phục vụ 20.000 yêu cầu mỗi '
            + 'ngày.',
          note: [
            t('Dịch quá tay. “Giao diện lập trình ứng dụng” là tiếng Việt '
              + 'đúng, nhưng người đọc và công cụ tìm kiếm thường tìm chữ '
              + '“API”. “Yêu cầu” thay cho “request” cũng vậy.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Em có join team làm API booking, deploy lên server và fix '
            + 'bug cho team.',
          note: [
            t('Tiếng Anh chêm vào câu nói thường ngày. Có đại từ nhân xưng, '
              + 'không nêu công nghệ, không có kết quả.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('CV dịch hết thuật ngữ thường đọc lên rất cứng và khó tìm theo '
              + 'từ khóa. Cách viết hợp lý nằm ở giữa: câu là tiếng Việt, '
              + 'tên gọi kỹ thuật là tiếng Anh.'),
          ],
        },
      ],
    },
    {
      id: 'keep-in-english',
      heading: 'Giữ nguyên tiếng Anh',
      blocks: [
        {
          kind: 'table',
          caption: 'Các nhóm từ nên giữ tiếng Anh',
          head: ['Nhóm', 'Ví dụ'],
          rows: [
            [
              'Chức danh',
              'Backend Developer, Senior Software Engineer, DevOps Engineer, '
              + 'QA Engineer, Automation Tester, BrSE, Tech Lead, Engineering '
              + 'Manager',
            ],
            ['Cấp bậc', 'Intern, Fresher, Junior, Middle, Senior'],
            [
              'Ngôn ngữ và framework',
              'Go, Java, Python, TypeScript, Node.js, React, Vue.js, Next.js, '
              + 'Spring Boot, .NET, Flutter, Kotlin, Swift',
            ],
            [
              'Dữ liệu, cloud và công cụ',
              'PostgreSQL, MySQL, Redis, Kafka, Docker, Kubernetes, '
              + 'Terraform, AWS, Google Cloud, Azure, GitHub Actions, GitLab '
              + 'CI, Jira',
            ],
            [
              'Tên phương pháp và kỹ thuật',
              'CI/CD, REST API, gRPC, microservices, unit test, code review, '
              + 'design system, A/B test, on-call, Scrum, Agile',
            ],
            [
              'Danh từ công việc mà developer vẫn nói bằng tiếng Anh',
              'deploy, refactor, release, hotfix, scale, cache, request, '
              + 'latency, sprint, backlog',
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            c('Middle'),
            t(' phổ biến trong tin tuyển dụng ở Việt Nam nhưng ít dùng ở '
              + 'nước ngoài. Trong CV tiếng Anh gửi công ty nước ngoài, nên '
              + 'viết chức danh không kèm chữ này.'),
          ],
        },
      ],
    },
    {
      id: 'write-in-vietnamese',
      heading: 'Viết bằng tiếng Việt',
      blocks: [
        { kind: 'paragraph', runs: [t('Phần còn lại của câu là tiếng Việt:')] },
        {
          kind: 'list',
          ordered: false,
          items: [
            [b('Khung câu:'), t(' động từ, từ nối và kết quả.')],
            [
              b('Động từ hành động đã có từ tiếng Việt tự nhiên:'),
              t(' thiết kế, xây dựng, phát triển, triển khai, tối ưu, tự '
                + 'động hóa, chuyển đổi, dẫn dắt, kèm cặp, giảm, tăng, rút '
                + 'ngắn.'),
            ],
            [
              b('Lĩnh vực kinh doanh:'),
              t(' thanh toán, thương mại điện tử, ngân hàng số, bảo hiểm. '
                + 'Riêng logistics là từ mượn đã quen, cứ giữ nguyên.'),
            ],
            [
              b('Đơn vị và số đếm:'),
              t(' triệu, nghìn, người dùng, giao dịch, ngày, tháng.'),
            ],
            [
              b('Con số:'),
              t(' viết theo kiểu Việt Nam, '),
              c('10.000'),
              t(' cho mười nghìn và '),
              c('1,9 giây'),
              t(' cho số thập phân. CV tiếng Anh viết '),
              c('10,000'),
              t(' và '),
              c('1.9 s'),
              t('.'),
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Tự động hóa quy trình release bằng GitHub Actions, rút ngắn '
            + 'mỗi lần deploy từ 40 phút còn 8 phút.',
          note: [
            t('Động từ tiếng Việt mở đầu câu. Trong câu, release và deploy '
              + 'là danh từ công việc nên giữ nguyên.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Automate quy trình phát hành bằng GitHub Actions, reduce '
            + 'thời gian triển khai từ 40 phút còn 8 phút.',
          note: [
            t('Làm ngược lại: động từ đã có từ tiếng Việt thì viết tiếng '
              + 'Anh, còn release và deploy thì lại dịch.'),
          ],
        },
      ],
    },
    {
      id: 'exact-names',
      heading: 'Viết tên đúng như dự án gốc',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Viết mỗi tên công nghệ đúng như chính dự án đó viết. Tin '
              + 'tuyển dụng cũng viết theo cách đó, nên tên viết đúng giúp '
              + 'từ khóa của bạn khớp khi có người tìm.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Vài tên hay bị viết sai',
          head: ['Viết đúng', 'Đừng viết'],
          rows: [
            ['Node.js', 'NodeJS, node'],
            ['PostgreSQL', 'Postgre'],
            ['JavaScript', 'Javascript'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Với tên có dạng viết tắt, ghi đầy đủ kèm viết tắt ở lần đầu, '
              + 'ví dụ '),
            c('Kubernetes (K8s)'),
            t(', sau đó dùng dạng nào cũng được.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Nếu không chắc, hãy mở trang chủ của dự án và chép đúng cách '
              + 'viết ở đó. Xem thêm bài '),
            a('ATS đọc được gì trong CV của bạn?', '/guide/ats-basics'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'titles-and-headlines',
      heading: 'Chức danh và dòng tiêu đề',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Dòng tiêu đề (headline) nằm ngay dưới tên bạn, gồm chức danh '
              + 'và ba, bốn kỹ năng chính. Chức danh kỹ thuật giữ tiếng Anh '
              + 'ở cả CV tiếng Việt lẫn CV tiếng Anh.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Bốn dòng tiêu đề mẫu',
          head: ['CV tiếng Việt', 'CV tiếng Anh'],
          rows: [
            [
              'Backend Developer · Go, PostgreSQL, Kafka',
              'Backend Developer · Go, PostgreSQL, Kafka',
            ],
            [
              'Senior Frontend Engineer · React, Next.js',
              'Senior Frontend Engineer · React, Next.js',
            ],
            [
              'BrSE · JLPT N2, Java, dự án Nhật Bản',
              'Bridge Software Engineer · JLPT N2, Java',
            ],
            [
              'Fresher Java Developer · Spring Boot',
              'Entry-level Java Developer · Spring Boot',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Giữ nguyên cấp bậc giữa hai bản. '),
            c('Fresher'),
            t(' thành '),
            c('Entry-level'),
            t(', không bao giờ thành '),
            c('Junior'),
            t(', vì đổi cấp bậc tức là khẳng định một điều khác về mình.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Kỹ sư Frontend cấp cao',
          note: [
            t('Nhà tuyển dụng tìm “Senior Frontend” có thể không thấy bạn, '
              + 'và tin tuyển dụng ở Việt Nam thường dùng chức danh tiếng '
              + 'Anh.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Lập trình viên đam mê công nghệ, ham học hỏi',
          note: [t('Không có gì để người đọc kiểm chứng.')],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Ngoại lệ: chức danh ngoài mảng kỹ thuật, và vị trí ở cơ quan '
              + 'nhà nước dùng chức danh tiếng Việt chính thức như '),
            c('Chuyên viên Công nghệ thông tin'),
            t(', thì nên viết bằng tiếng Việt.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Trên aboutme.vn, dòng này là ô Tiêu đề trong phần Thông tin '
              + 'cá nhân.'),
          ],
        },
      ],
    },
    {
      id: 'no-pronouns',
      heading: 'Không dùng đại từ, bắt đầu bằng động từ',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Mỗi gạch đầu dòng bắt đầu bằng động từ. Đừng dùng '),
            c('tôi'),
            t(', '),
            c('em'),
            t(' hay '),
            c('I'),
            t(' làm chủ ngữ.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Em đã tham gia viết unit test cho module thanh toán.',
          note: [
            t('Mở đầu bằng đại từ, và “tham gia” không cho biết bạn đã làm '
              + 'gì.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Viết unit test cho module thanh toán bằng Jest, nâng test '
            + 'coverage từ 45% lên 80%.',
          note: [t('Mở đầu bằng động từ, có công nghệ và có kết quả.')],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Cách viết từng gạch đầu dòng cho có kết quả nằm ở bài '),
            a(
              'Viết gạch đầu dòng có kết quả, không chỉ có nhiệm vụ',
              '/guide/achievement-bullets',
            ),
            t('.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Tạo CV của bạn', to: '/app/resumes' },
    { label: 'Xem mẫu CV', to: '/templates' },
  ],
  sources: [
    { label: 'Trang chủ Node.js', href: 'https://nodejs.org/' },
    { label: 'Trang chủ PostgreSQL', href: 'https://www.postgresql.org/' },
    { label: 'Trang chủ Kubernetes', href: 'https://kubernetes.io/' },
  ],
};

export default article;
