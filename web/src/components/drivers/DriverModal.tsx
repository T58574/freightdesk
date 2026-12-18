import React, { useState, useEffect } from 'react';
import type { Driver } from '../../types';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import { Modal } from '../ui/Modal';
import { Copy, Check, Shield, Pencil } from 'lucide-react';
import { api } from '../../lib/api';

export interface DriverModalProps {
  isOpen: boolean;
  onClose: () => void;
  driver?: Driver | null; // null => режим создания нового водителя
  initialEditMode?: boolean;
  onSaved: () => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const DriverModal: React.FC<DriverModalProps> = ({
  isOpen,
  onClose,
  driver,
  initialEditMode = false,
  onSaved,
  onNotify,
}) => {
  const isCreate = !driver;
  const [isEditMode, setIsEditMode] = useState<boolean>(isCreate || initialEditMode);
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const [fullName, setFullName] = useState<string>('');
  const [phone, setPhone] = useState<string>('');
  const [license, setLicense] = useState<string>('');
  const [passport, setPassport] = useState<string>('');
  const [issueDate, setIssueDate] = useState<string>('');
  const [divisionCode, setDivisionCode] = useState<string>('');
  const [registration, setRegistration] = useState<string>('');
  const [status, setStatus] = useState<string>('active');

  useEffect(() => {
    if (!isOpen) return;
    if (isCreate) {
      setIsEditMode(true);
      setFullName('');
      setPhone('');
      setLicense('');
      setPassport('');
      setIssueDate('');
      setDivisionCode('');
      setRegistration('');
      setStatus('active');
    } else if (driver) {
      setIsEditMode(initialEditMode);
      setFullName(driver.full_name || '');
      setPhone(driver.phone || '');
      setLicense(driver.license_number || '');
      setPassport(driver.passport_series_num || '');
      setStatus(driver.status || 'active');
      setIssueDate('');
      setDivisionCode('');
      setRegistration('');

      // Загрузка расшифрованных ПДн с сервера
      api.getDriver(driver.id)
        .then((res) => {
          if (res && res.passport_pii) {
            setPassport(res.passport_pii.series_number || driver.passport_series_num || '');
            setIssueDate(res.passport_pii.issue_date || '');
            setDivisionCode(res.passport_pii.division_code || '');
            setRegistration(res.passport_pii.registration || '');
          }
        })
        .catch(() => {});
    }
  }, [isOpen, driver, isCreate, initialEditMode]);

  const copyToClipboard = (text: string, key: string, label: string) => {
    if (!text || text === '-' || text === '—') return;
    void navigator.clipboard.writeText(text);
    setCopiedKey(key);
    onNotify?.('success', `${label} скопировано в буфер`);
    setTimeout(() => setCopiedKey(null), 1500);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!fullName.trim()) {
      onNotify?.('error', 'Укажите ФИО водителя');
      return;
    }

    setIsSubmitting(true);
    try {
      if (isCreate) {
        await api.createDriver({
          full_name: fullName.trim(),
          phone: phone.trim(),
          license_number: license.trim(),
          status: 'active',
          passport_pii: {
            series_number: passport.trim(),
            issue_date: issueDate.trim(),
            division_code: divisionCode.trim(),
            registration: registration.trim(),
          },
        });
        onNotify?.('success', `Водитель «${fullName.trim()}» успешно создан`);
      } else if (driver) {
        await api.updateDriver(driver.id, {
          full_name: fullName.trim(),
          phone: phone.trim(),
          license_number: license.trim(),
          passport_series_num: passport.trim(),
          status,
          passport_pii: {
            series_number: passport.trim(),
            issue_date: issueDate.trim(),
            division_code: divisionCode.trim(),
            registration: registration.trim(),
          },
        });
        onNotify?.('success', `Данные водителя «${fullName.trim()}» обновлены`);
      }
      onSaved();
      onClose();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка сохранения данных водителя');
    } finally {
      setIsSubmitting(false);
    }
  };

  const title = isCreate
    ? 'Добавление водителя'
    : isEditMode
    ? `Редактирование: ${driver?.full_name}`
    : `Карточка водителя: ${driver?.full_name}`;

  return (
    <Modal isOpen={isOpen} onClose={onClose} title={title}>
      <div className="p-4 space-y-4 text-xs">
        {/* Индикатор безопасности ГОСТ 152-ФЗ */}
        <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[11px] text-[var(--text-secondary)]">
          <div className="flex items-center gap-2">
            <Shield className="w-3.5 h-3.5 text-emerald-500" />
            <span>Паспортные данные защищены шифрованием AES-256 (152-ФЗ)</span>
          </div>
          {!isCreate && !isEditMode && (
            <Button
              variant="pill"
              size="sm"
              onClick={() => setIsEditMode(true)}
              className="h-6 text-xs gap-1 font-medium"
            >
              <Pencil className="w-3 h-3" />
              <span>Изменить</span>
            </Button>
          )}
        </div>

        {isEditMode ? (
          /* Форма создания или редактирования */
          <form onSubmit={handleSubmit} className="space-y-3">
            <div>
              <label className="font-medium text-[var(--text-primary)] block mb-1">
                ФИО Водителя *
              </label>
              <Input
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                placeholder="Иванов Иван Иванович"
                required
                className="h-8 text-xs"
              />
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Телефон</label>
                <Input
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  placeholder="+7 (999) 000-00-00"
                  className="h-8 text-xs"
                />
              </div>
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Номер ВУ (права)</label>
                <Input
                  value={license}
                  onChange={(e) => setLicense(e.target.value)}
                  placeholder="99 00 123456"
                  className="h-8 text-xs font-mono"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Паспорт (серия и номер)</label>
                <Input
                  value={passport}
                  onChange={(e) => setPassport(e.target.value)}
                  placeholder="45 12 345678"
                  className="h-8 text-xs font-mono"
                />
              </div>
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Дата выдачи</label>
                <Input
                  value={issueDate}
                  onChange={(e) => setIssueDate(e.target.value)}
                  placeholder="ДД.ММ.ГГГГ"
                  className="h-8 text-xs"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Код подразделения</label>
                <Input
                  value={divisionCode}
                  onChange={(e) => setDivisionCode(e.target.value)}
                  placeholder="770-001"
                  className="h-8 text-xs font-mono"
                />
              </div>
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Статус</label>
                <select
                  value={status}
                  onChange={(e) => setStatus(e.target.value)}
                  className="ds-input h-8 py-0 text-xs w-full"
                >
                  <option value="active">Активен</option>
                  <option value="on_trip">В рейсе</option>
                  <option value="archived">В архиве</option>
                </select>
              </div>
            </div>

            <div>
              <label className="font-medium text-[var(--text-primary)] block mb-1">Адрес регистрации</label>
              <Input
                value={registration}
                onChange={(e) => setRegistration(e.target.value)}
                placeholder="г. Москва, ул. Ленина..."
                className="h-8 text-xs"
              />
            </div>

            <div className="flex items-center justify-end gap-2 pt-3 border-t border-[var(--border-subtle)]">
              {!isCreate && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setIsEditMode(false)}
                  className="h-8 text-xs"
                >
                  Назад к просмотру
                </Button>
              )}
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={onClose}
                className="h-8 text-xs"
              >
                Отмена
              </Button>
              <Button
                type="submit"
                variant="primary"
                size="sm"
                disabled={isSubmitting}
                className="h-8 text-xs font-semibold"
              >
                {isSubmitting ? 'Сохранение...' : isCreate ? 'Создать водителя' : 'Сохранить изменения'}
              </Button>
            </div>
          </form>
        ) : (
          /* Режим быстрого просмотра с 1-клик копированием */
          <div className="space-y-2.5 text-xs">
            {/* ФИО */}
            <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
              <div>
                <span className="text-[11px] text-[var(--text-tertiary)] block">ФИО Водителя</span>
                <span className="font-semibold text-sm text-[var(--text-primary)]">
                  {fullName || driver?.full_name}
                </span>
              </div>
              <button
                type="button"
                onClick={() => copyToClipboard(fullName || driver?.full_name || '', 'name', 'ФИО')}
                className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                title="Скопировать ФИО"
              >
                {copiedKey === 'name' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </button>
            </div>

            <div className="grid grid-cols-2 gap-2">
              {/* Телефон */}
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Телефон</span>
                  <span className="font-mono font-medium text-[var(--text-primary)]">
                    {phone || '—'}
                  </span>
                </div>
                {phone && (
                  <button
                    type="button"
                    onClick={() => copyToClipboard(phone, 'phone', 'Телефон')}
                    className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                    title="Скопировать телефон"
                  >
                    {copiedKey === 'phone' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                  </button>
                )}
              </div>

              {/* ВУ */}
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Номер ВУ (права)</span>
                  <span className="font-mono font-medium text-[var(--text-primary)]">
                    {license || '—'}
                  </span>
                </div>
                {license && (
                  <button
                    type="button"
                    onClick={() => copyToClipboard(license, 'license', 'ВУ')}
                    className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                    title="Скопировать номер прав"
                  >
                    {copiedKey === 'license' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                  </button>
                )}
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2">
              {/* Паспорт */}
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Паспорт</span>
                  <span className="font-mono font-medium text-[var(--text-primary)]">
                    {passport || '—'}
                  </span>
                </div>
                {passport && (
                  <button
                    type="button"
                    onClick={() => copyToClipboard(passport, 'passport', 'Паспорт')}
                    className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                    title="Скопировать паспорт"
                  >
                    {copiedKey === 'passport' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                  </button>
                )}
              </div>

              {/* Дата выдачи */}
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Дата выдачи</span>
                  <span className="font-mono font-medium text-[var(--text-primary)]">
                    {issueDate || '—'}
                  </span>
                </div>
                {issueDate && (
                  <button
                    type="button"
                    onClick={() => copyToClipboard(issueDate, 'issueDate', 'Дату выдачи')}
                    className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                    title="Скопировать дату выдачи"
                  >
                    {copiedKey === 'issueDate' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                  </button>
                )}
              </div>
            </div>

            {/* Регистрация */}
            {registration && (
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Адрес регистрации</span>
                  <span className="text-xs text-[var(--text-primary)]">{registration}</span>
                </div>
                <button
                  type="button"
                  onClick={() => copyToClipboard(registration, 'registration', 'Адрес регистрации')}
                  className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                  title="Скопировать адрес"
                >
                  {copiedKey === 'registration' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                </button>
              </div>
            )}

            <div className="flex justify-end pt-3 border-t border-[var(--border-subtle)]">
              <Button variant="outline" size="sm" onClick={onClose}>
                Закрыть
              </Button>
            </div>
          </div>
        )}
      </div>
    </Modal>
  );
};
