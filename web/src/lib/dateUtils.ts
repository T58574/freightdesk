/**
 * dateUtils.ts — Высокоточные утилиты умного форматирования дат и времени для логистических заявок
 */

/**
 * Умное форматирование даты и времени:
 * - "Сегодня, 14:35"
 * - "Вчера, 19:10"
 * - "24 сен, 12:00" (текущий год)
 * - "18 ноя 2025, 09:30" (прошлые года)
 */
export function formatSmartDateTime(dateStr?: string | null): string {
  if (!dateStr) return '—';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return dateStr;

  const now = new Date();
  const isToday =
    d.getDate() === now.getDate() &&
    d.getMonth() === now.getMonth() &&
    d.getFullYear() === now.getFullYear();

  const yesterday = new Date(now);
  yesterday.setDate(yesterday.getDate() - 1);
  const isYesterday =
    d.getDate() === yesterday.getDate() &&
    d.getMonth() === yesterday.getMonth() &&
    d.getFullYear() === yesterday.getFullYear();

  const timeStr = d.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });

  if (isToday) {
    return `Сегодня, ${timeStr}`;
  }
  if (isYesterday) {
    return `Вчера, ${timeStr}`;
  }

  const monthNames = [
    'янв', 'фев', 'мар', 'апр', 'май', 'июн',
    'июл', 'авг', 'сен', 'окт', 'ноя', 'дек',
  ];
  const day = d.getDate();
  const month = monthNames[d.getMonth()];

  if (d.getFullYear() === now.getFullYear()) {
    return `${day} ${month}, ${timeStr}`;
  }
  return `${day} ${month} ${d.getFullYear()}, ${timeStr}`;
}

/**
 * Краткое форматирование даты:
 * - "Сегодня"
 * - "Вчера"
 * - "24 сен" (текущий год)
 * - "18 ноя 2025" (прошлые года)
 */
export function formatSmartDateOnly(dateStr?: string | null): string {
  if (!dateStr) return '—';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return dateStr;

  const now = new Date();
  const isToday =
    d.getDate() === now.getDate() &&
    d.getMonth() === now.getMonth() &&
    d.getFullYear() === now.getFullYear();

  const yesterday = new Date(now);
  yesterday.setDate(yesterday.getDate() - 1);
  const isYesterday =
    d.getDate() === yesterday.getDate() &&
    d.getMonth() === yesterday.getMonth() &&
    d.getFullYear() === yesterday.getFullYear();

  if (isToday) return 'Сегодня';
  if (isYesterday) return 'Вчера';

  const monthNames = [
    'янв', 'фев', 'мар', 'апр', 'май', 'июн',
    'июл', 'авг', 'сен', 'окт', 'ноя', 'дек',
  ];
  const day = d.getDate();
  const month = monthNames[d.getMonth()];

  if (d.getFullYear() === now.getFullYear()) {
    return `${day} ${month}`;
  }
  return `${day} ${month} ${d.getFullYear()}`;
}
