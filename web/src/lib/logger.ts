// Frontend Centralized Logger & Telemetry Reporter
// Отправляет ошибки и ключевые события интерфейса в backend logs/frontend.log и logs/combined.log

type LogLevel = 'INFO' | 'WARN' | 'ERROR' | 'DEBUG';

interface ClientLogMessage {
  level: LogLevel;
  component: string;
  message: string;
  url?: string;
  stack?: string;
  details?: Record<string, any>;
}

class ClientLogger {
  private endpoint = '/api/v1/telemetry/log';

  constructor() {
    this.setupGlobalHandlers();
  }

  private setupGlobalHandlers() {
    if (typeof window === 'undefined') return;

    window.addEventListener('error', (event) => {
      this.error('WindowError', event.message, {
        filename: event.filename,
        lineno: event.lineno,
        colno: event.colno,
        stack: event.error?.stack,
      });
    });

    window.addEventListener('unhandledrejection', (event) => {
      const reason = event.reason;
      const message = typeof reason === 'string' ? reason : reason?.message || 'Unhandled Promise Rejection';
      this.error('UnhandledRejection', message, {
        stack: reason?.stack,
      });
    });
  }

  private send(logEntry: ClientLogMessage) {
    const payload = {
      ...logEntry,
      url: logEntry.url || (typeof window !== 'undefined' ? window.location.pathname + window.location.search : ''),
    };

    // Всегда логируем в локальную консоль разработчика
    const consolePrefix = `[${logEntry.component}]`;
    if (logEntry.level === 'ERROR') {
      console.error(consolePrefix, logEntry.message, logEntry.details || '');
    } else if (logEntry.level === 'WARN') {
      console.warn(consolePrefix, logEntry.message, logEntry.details || '');
    } else {
      console.log(consolePrefix, logEntry.message, logEntry.details || '');
    }

    // Асинхронная отправка на бэкенд в неблокирующем режиме
    try {
      fetch(this.endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
        keepalive: true,
      }).catch(() => {
        // Игнорируем сетевые ошибки отправки телеметрии, если сервер перезапускается
      });
    } catch {
      // Игнорируем сбои окружения
    }
  }

  info(component: string, message: string, details?: Record<string, any>) {
    this.send({ level: 'INFO', component, message, details });
  }

  warn(component: string, message: string, details?: Record<string, any>) {
    this.send({ level: 'WARN', component, message, details });
  }

  error(component: string, message: string, details?: Record<string, any>) {
    const stack = details?.stack || (details instanceof Error ? details.stack : undefined);
    this.send({ level: 'ERROR', component, message, stack, details });
  }
}

export const logger = new ClientLogger();
