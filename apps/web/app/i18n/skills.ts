import type { EvidenceFilter } from '../components/skills/skillEvidenceState';
import type { WorkspaceCopy } from './workspace';

export type SkillsCopy = {
  readonly title: string;
  readonly lead: string;
  readonly privateNote: string;
  readonly reload: string;
  readonly reloaded: string;
  readonly resumeLabel: string;
  readonly allResumes: string;
  readonly filterLabel: string;
  readonly filterLabels: Readonly<Record<EvidenceFilter, string>>;
  readonly filterAll: (n: number) => string;
  readonly filterGithub: (n: number) => string;
  readonly filterProject: (n: number) => string;
  readonly filterNone: (n: number) => string;
  readonly filterName: (label: string, n: number) => string;
  readonly listLabel: string;
  readonly stateGithub: string;
  readonly stateProject: string;
  readonly stateNone: string;
  readonly listedOn: string;
  readonly projectsLabel: (skill: string) => string;
  readonly githubItems: (n: number) => string;
  readonly noGithubItems: string;
  readonly writtenAs: (text: string) => string;
  readonly notShown: string;
  readonly moreProjects: (n: number) => string;
  readonly fewerProjects: string;
  readonly noneHint: string;
  readonly openResume: (title: string) => string;
  readonly openProjects: string;
  readonly matchNote: string;
  readonly githubNote: string;
  readonly assistantNote: string;
  readonly assistantLink: string;
  readonly emptyResumesTitle: string;
  readonly emptyResumesBody: string;
  readonly createResume: string;
  readonly openResumes: string;
  readonly emptySkillsTitle: string;
  readonly emptySkillsBody: string;
  readonly emptyLibrary: string;
  readonly emptyFilter: string;
  readonly truncated: string;
  readonly loading: string;
  readonly loadFailed: string;
  readonly rateLimited: string;
  readonly tryAgain: string;
  readonly showing: (n: number) => string;
};

const viLabels: Record<EvidenceFilter, string> = {
  all: 'Tất cả',
  github: 'Có bằng chứng GitHub',
  project: 'Có dự án',
  none: 'Chưa có bằng chứng',
};

const enLabels: Record<EvidenceFilter, string> = {
  all: 'All',
  github: 'GitHub evidence',
  project: 'In a project',
  none: 'No evidence yet',
};

function count(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

export const skillsCopy: WorkspaceCopy<SkillsCopy> = {
  vi: {
    title: 'Kỹ năng',
    lead: 'Xem kỹ năng nào trong CV của bạn đã có dự án hoặc bằng chứng '
      + 'GitHub đi kèm.',
    privateNote: 'Chỉ mình bạn thấy trang này. Trang không chấm điểm, và '
      + 'không có gì ở đây xuất hiện trên CV công khai.',
    reload: 'Tải lại',
    reloaded: 'Đã tải lại.',
    resumeLabel: 'CV',
    allResumes: 'Tất cả CV',
    filterLabel: 'Lọc theo bằng chứng',
    filterLabels: viLabels,
    filterAll: (n) => `${viLabels.all} · ${n}`,
    filterGithub: (n) => `${viLabels.github} · ${n}`,
    filterProject: (n) => `${viLabels.project} · ${n}`,
    filterNone: (n) => `${viLabels.none} · ${n}`,
    filterName: (label, n) => `${label}, ${n} kỹ năng`,
    listLabel: 'Kỹ năng trong CV của bạn',
    stateGithub: 'Có trong dự án kèm bằng chứng GitHub',
    stateProject: 'Có trong dự án',
    stateNone: 'Chưa có bằng chứng',
    listedOn: 'Có trong CV:',
    projectsLabel: (skill) => `Dự án dùng ${skill}`,
    githubItems: (n) => `${n} mục GitHub đã xác nhận`,
    noGithubItems: 'chưa gắn mục GitHub nào',
    writtenAs: (text) => `ghi là “${text}”`,
    notShown: 'chưa hiện trên CV nào có kỹ năng này',
    moreProjects: (n) => `Xem thêm ${n} dự án`,
    fewerProjects: 'Thu gọn',
    noneHint: 'Chưa có dự án nào trong thư viện ghi công nghệ này. Nếu bạn '
      + 'đã dùng trong một dự án, hãy thêm vào phần Công nghệ của dự án đó. '
      + 'Nếu tên viết chưa đúng, hãy sửa trong CV.',
    openResume: (title) => `Mở CV “${title}”`,
    openProjects: 'Mở Dự án',
    matchNote: 'Trang này so tên kỹ năng với phần Công nghệ của từng dự án, '
      + 'không phân biệt chữ hoa, chữ thường và số phiên bản. Một mục ghi '
      + 'nhiều kỹ năng cách nhau bằng dấu phẩy hoặc dấu chấm phẩy được tách '
      + 'thành từng kỹ năng. Nhãn nhóm ở đầu như “Backend:” và phần trong '
      + 'ngoặc đơn, như “Django” trong “Python (Django)”, được bỏ qua. Tên có '
      + 'dấu gạch chéo như CI/CD hay HTML/CSS được giữ nguyên là một kỹ năng. '
      + 'Muốn tính riêng từng kỹ năng, hãy viết ngoài ngoặc và cách nhau bằng '
      + 'dấu phẩy, ví dụ HTML, CSS.',
    githubNote: 'Bằng chứng GitHub là kho mã, pull request hoặc bản phát '
      + 'hành bạn đã gắn vào dự án. GitHub xác nhận bạn là tác giả hoặc chủ '
      + 'sở hữu của mục đó, không xác nhận kỹ năng.',
    assistantNote: 'Trợ lý AI của bạn có thể đọc trang này để gợi ý bước '
      + 'tiếp theo hoặc giúp bạn luyện phỏng vấn.',
    assistantLink: 'Xem cách kết nối',
    emptyResumesTitle: 'Bạn chưa có CV nào',
    emptyResumesBody: 'Hãy tạo một CV và thêm phần Kỹ năng để xem bằng '
      + 'chứng ở đây.',
    createResume: 'Tạo CV',
    openResumes: 'Mở danh sách CV',
    emptySkillsTitle: 'Chưa có kỹ năng nào trong CV',
    emptySkillsBody: 'Hãy thêm phần Kỹ năng vào CV. Ghi mỗi kỹ năng một '
      + 'mục, hoặc nhiều kỹ năng cách nhau bằng dấu phẩy.',
    emptyLibrary: 'Thư viện dự án đang trống nên chưa có kỹ năng nào có '
      + 'bằng chứng. Hãy viết một dự án và ghi các công nghệ bạn đã dùng.',
    emptyFilter: 'Không có kỹ năng nào trong nhóm này.',
    truncated: 'Trang chỉ hiện 100 kỹ năng đầu tiên.',
    loading: 'Đang tải kỹ năng',
    loadFailed: 'Không tải được trang Kỹ năng.',
    rateLimited: 'Bạn thao tác hơi nhanh. Hãy thử lại sau ít phút.',
    tryAgain: 'Thử lại',
    showing: (n) => `Đang hiện ${n} kỹ năng`,
  },
  en: {
    title: 'Skills',
    lead: 'See which skills on your resumes have a project or GitHub '
      + 'evidence behind them.',
    privateNote: 'Only you see this page. It gives no score, and nothing '
      + 'here appears on a public resume.',
    reload: 'Reload',
    reloaded: 'Reloaded.',
    resumeLabel: 'Resume',
    allResumes: 'All resumes',
    filterLabel: 'Filter by evidence',
    filterLabels: enLabels,
    filterAll: (n) => `${enLabels.all} · ${n}`,
    filterGithub: (n) => `${enLabels.github} · ${n}`,
    filterProject: (n) => `${enLabels.project} · ${n}`,
    filterNone: (n) => `${enLabels.none} · ${n}`,
    filterName: (label, n) => `${label}, ${count(n, 'skill', 'skills')}`,
    listLabel: 'Skills on your resumes',
    stateGithub: 'In a project with GitHub evidence',
    stateProject: 'In a project',
    stateNone: 'No evidence yet',
    listedOn: 'Listed on:',
    projectsLabel: (skill) => `Projects that use ${skill}`,
    githubItems: (n) =>
      count(n, 'confirmed GitHub item', 'confirmed GitHub items'),
    noGithubItems: 'no GitHub items attached',
    writtenAs: (text) => `written as “${text}”`,
    notShown: 'not shown on a resume that lists this skill',
    moreProjects: (n) =>
      `Show ${count(n, 'more project', 'more projects')}`,
    fewerProjects: 'Show fewer',
    noneHint: 'No project in your library names this technology. If you '
      + 'used it in a project, add it to that project\'s technologies. If '
      + 'the name is written wrong, fix it on your resume.',
    openResume: (title) => `Open resume “${title}”`,
    openProjects: 'Open Projects',
    matchNote: 'This page compares each skill name with the technologies of '
      + 'each project, ignoring letter case and version numbers. An entry that '
      + 'lists several skills separated by commas or semicolons is split into '
      + 'single skills. A group label in front, such as “Backend:”, and '
      + 'anything in parentheses, such as “Django” in “Python (Django)”, are '
      + 'left out. A name with a slash, such as CI/CD or HTML/CSS, stays one '
      + 'skill. To count skills apart, write them outside parentheses with '
      + 'commas between them, such as HTML, CSS.',
    githubNote: 'GitHub evidence is a repository, pull request or release '
      + 'you attached to a project. GitHub confirms that you authored or own '
      + 'that item, not the skill.',
    assistantNote: 'Your AI assistant can read this page to suggest next '
      + 'steps or help you practice for an interview.',
    assistantLink: 'See how to connect',
    emptyResumesTitle: 'You have no resumes yet',
    emptyResumesBody: 'Create a resume and add a Skills section to see '
      + 'evidence here.',
    createResume: 'Create a resume',
    openResumes: 'Open your resumes',
    emptySkillsTitle: 'No skills on your resumes yet',
    emptySkillsBody: 'Add a Skills section to a resume. Write one skill per '
      + 'entry, or several separated by commas.',
    emptyLibrary: 'Your project library is empty, so no skill has evidence '
      + 'yet. Write a project and name the technologies you used.',
    emptyFilter: 'No skills in this group.',
    truncated: 'The page shows the first 100 skills only.',
    loading: 'Loading skills',
    loadFailed: 'Couldn\'t load your skills.',
    rateLimited: 'Too many requests. Try again in a few minutes.',
    tryAgain: 'Try again',
    showing: (n) => `Showing ${count(n, 'skill', 'skills')}`,
  },
};
