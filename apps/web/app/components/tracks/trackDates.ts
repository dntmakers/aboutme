import type { Locale } from '@/i18n/locale';

const WEEKDAYS: Record<Locale, readonly string[]> = {
  vi: ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7'],
  en: ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'],
};

interface DateParts {
  readonly year: number;
  readonly month: number;
  readonly day: number;
  readonly utc: Date;
}

function partsOf(date: string): DateParts {
  const [year = 0, month = 1, day = 1] = date.split('-').map(Number);
  return {
    year, month, day, utc: new Date(Date.UTC(year, month - 1, day)),
  };
}

export function monthKey(date: string): string {
  return date.slice(0, 7);
}

export function monthHeading(date: string, locale: Locale): string {
  const { year, month, utc } = partsOf(date);
  if (locale === 'vi') return `Tháng ${month}, ${year}`;
  return new Intl.DateTimeFormat('en-US', {
    month: 'long', year: 'numeric', timeZone: 'UTC',
  }).format(utc);
}

export function dayOfMonth(date: string): string {
  return String(partsOf(date).day);
}

export function weekday(date: string, locale: Locale): string {
  return WEEKDAYS[locale][partsOf(date).utc.getUTCDay()] ?? '';
}

export function fullDate(date: string, locale: Locale): string {
  const { year, utc } = partsOf(date);
  if (locale === 'vi') return `${shortDate(date, locale)}/${year}`;
  return new Intl.DateTimeFormat('en-US', {
    month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC',
  }).format(utc);
}

export function spokenDate(date: string, locale: Locale): string {
  const day = new Intl.DateTimeFormat(locale === 'vi' ? 'vi-VN' : 'en-US', {
    weekday: 'long', timeZone: 'UTC',
  }).format(partsOf(date).utc);
  return `${day}, ${fullDate(date, locale)}`;
}

export function shortDate(date: string, locale: Locale): string {
  const { month, day, utc } = partsOf(date);
  const two = (value: number) => String(value).padStart(2, '0');
  if (locale === 'vi') return `${two(day)}/${two(month)}`;
  return new Intl.DateTimeFormat('en-US', {
    month: 'short', day: 'numeric', timeZone: 'UTC',
  }).format(utc);
}
