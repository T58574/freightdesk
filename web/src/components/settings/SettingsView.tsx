import React, { useState, useEffect } from 'react';
import { api } from '../../lib/api';
import type { SettingsResponse, Company, DailyQuotaStatus } from '../../types';
import {
  Building2,
  Radio,
  FileCheck,
  User,
  Shield,
  KeyRound,
  CheckCircle2,
  AlertCircle,
  Eye,
  EyeOff,
  Upload,
  Save,
  Lock,
  Gauge,
  Clock,
  X,
  Trash2,
  ChevronDown,
  ChevronUp,
  Sparkles,
  ImageIcon,
} from 'lucide-react';
import { Button } from '../ui/Button';
import { Badge } from '../ui/Badge';
import { SegmentedControl } from '../ui/SegmentedControl';

type SettingsTab = 'company' | 'ati' | 'facsimile' | 'profile';

interface SettingsViewProps {
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const SettingsView: React.FC<SettingsViewProps> = ({ onNotify }) => {
  const [activeTab, setActiveTab] = useState<SettingsTab>('company');
  const [loading, setLoading] = useState<boolean>(true);
  const [saving, setSaving] = useState<boolean>(false);
  const [settings, setSettings] = useState<SettingsResponse | null>(null);

  // 1. Company
  const [companyForm, setCompanyForm] = useState<Partial<Company>>({
    name: '',
    inn: '',
    kpp: '',
    ogrn: '',
    address: '',
    director_title: 'Генеральный директор',
    director_name: '',
    phone: '',
    email: '',
    bank_name: '',
    bik: '',
    corr_account: '',
    curr_account: '',
    basis: 'Устава',
  });
  const [showExtraCompany, setShowExtraCompany] = useState<boolean>(false);

  // 2. ATI.SU
  const [atiId, setAtiId] = useState<string>('');
  const [atiToken, setAtiToken] = useState<string>('');
  const [showToken, setShowToken] = useState<boolean>(false);
  const [pollingEnabled, setPollingEnabled] = useState<boolean>(true);
  const [dailyQuota, setDailyQuota] = useState<DailyQuotaStatus | null>(null);

  // 3. User Profile
  const [fullName, setFullName] = useState<string>('');
  const [userEmail, setUserEmail] = useState<string>('');
  const [newPassword, setNewPassword] = useState<string>('');
  const [confirmPassword, setConfirmPassword] = useState<string>('');

  // 4. Facsimiles
  const [stampUploading, setStampUploading] = useState<boolean>(false);
  const [sigUploading, setSigUploading] = useState<boolean>(false);
  const [stampPreview, setStampPreview] = useState<string | null>(null);
  const [sigPreview, setSigPreview] = useState<string | null>(null);

  // Сообщение внутри формы
  const [feedback, setFeedback] = useState<{ type: 'success' | 'error'; message: string } | null>(null);

  const loadSettings = async () => {
    setLoading(true);
    try {
      const [data, quotaRes] = await Promise.all([
        api.getSettings(),
        api.getDailyQuota().catch(() => null),
      ]);
      setSettings(data);
      if (quotaRes && quotaRes.success && quotaRes.daily_quota) {
        setDailyQuota(quotaRes.daily_quota);
      }
      if (data.company) {
        setCompanyForm({
          name: data.company.name || '',
          inn: data.company.inn || '',
          kpp: data.company.kpp || '',
          ogrn: data.company.ogrn || '',
          address: data.company.address || '',
          director_title: data.company.director_title || 'Генеральный директор',
          director_name: data.company.director_name || '',
          phone: data.company.phone || '',
          email: data.company.email || '',
          bank_name: data.company.bank_name || '',
          bik: data.company.bik || '',
          corr_account: data.company.corr_account || '',
          curr_account: data.company.curr_account || '',
          basis: data.company.basis || 'Устава',
        });
      }
      if (data.ati) {
        setAtiId(data.ati.ati_id || '');
        setPollingEnabled(data.ati.polling_enabled ?? true);
      }
      if (data.user) {
        setFullName(data.user.full_name || '');
        setUserEmail(data.user.email || '');
      }
    } catch (err: any) {
      setFeedback({ type: 'error', message: err.message || 'Ошибка загрузки настроек' });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadSettings();
  }, []);

  const handleFillSampleCompany = () => {
    setCompanyForm({
      name: 'ООО «Логистик Экспресс»',
      inn: '7701234567',
      kpp: '770101001',
      ogrn: '1157746123456',
      address: '125009, г. Москва, ул. Тверская, д. 10',
      director_title: 'Генеральный директор',
      director_name: 'Иванов Иван Иванович',
      phone: '+7 (495) 123-45-67',
      email: 'dispatch@logist.ru',
      bank_name: 'ПАО Сбербанк г. Москва',
      bik: '044525225',
      corr_account: '30101810400000000225',
      curr_account: '40702810938000012345',
      basis: 'Устава',
    });
    setShowExtraCompany(true);
    onNotify?.('info', 'Типовые реквизиты подставлены в форму');
  };

  const handleSaveCompany = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setFeedback(null);
    try {
      const res = await api.updateCompany(companyForm);
      setFeedback({ type: 'success', message: 'Реквизиты организации успешно сохранены' });
      onNotify?.('success', 'Реквизиты организации обновлены для формирования договоров');
      if (res.company) {
        setCompanyForm((prev) => ({ ...prev, ...res.company }));
      }
    } catch (err: any) {
      setFeedback({ type: 'error', message: err.message || 'Ошибка сохранения реквизитов' });
      onNotify?.('error', err.message || 'Ошибка сохранения реквизитов');
    } finally {
      setSaving(false);
    }
  };

  const handleSaveATI = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setFeedback(null);
    try {
      await api.updateATI({
        ati_id: atiId.trim(),
        token: atiToken.trim() ? atiToken.trim() : undefined,
        stealth_list_id: '',
        polling_enabled: pollingEnabled,
      });
      setFeedback({
        type: 'success',
        message: 'Параметры биржи ATI.SU обновлены и защищены шифрованием AES-256',
      });
      onNotify?.('success', 'Настройки ATI.SU успешно сохранены');
      setAtiToken('');
      await loadSettings();
    } catch (err: any) {
      setFeedback({ type: 'error', message: err.message || 'Ошибка сохранения настроек ATI.SU' });
      onNotify?.('error', err.message || 'Ошибка сохранения настроек ATI.SU');
    } finally {
      setSaving(false);
    }
  };

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    if (newPassword && newPassword !== confirmPassword) {
      setFeedback({ type: 'error', message: 'Введенные пароли не совпадают' });
      return;
    }
    setSaving(true);
    setFeedback(null);
    try {
      await api.updateProfile({
        full_name: fullName.trim(),
        email: userEmail.trim(),
        new_password: newPassword ? newPassword : undefined,
      });
      setFeedback({ type: 'success', message: 'Профиль пользователя успешно обновлен' });
      onNotify?.('success', 'Профиль пользователя обновлен');
      setNewPassword('');
      setConfirmPassword('');
    } catch (err: any) {
      setFeedback({ type: 'error', message: err.message || 'Ошибка обновления профиля' });
      onNotify?.('error', err.message || 'Ошибка обновления профиля');
    } finally {
      setSaving(false);
    }
  };

  const handleStampUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      setStampPreview(event.target?.result as string);
    };
    reader.readAsDataURL(file);

    setStampUploading(true);
    try {
      await api.uploadStamp(file);
      onNotify?.('success', `Печать «${file.name}» успешно загружена`);
      await loadSettings();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка загрузки печати');
    } finally {
      setStampUploading(false);
    }
  };

  const handleDeleteStamp = async () => {
    if (!window.confirm('Удалить сохранённую печать организации?')) return;
    try {
      await api.deleteFacsimile('stamp');
      setStampPreview(null);
      onNotify?.('info', 'Печать удалена');
      await loadSettings();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления печати');
    }
  };

  const handleSigUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      setSigPreview(event.target?.result as string);
    };
    reader.readAsDataURL(file);

    setSigUploading(true);
    try {
      await api.uploadSignature(file);
      onNotify?.('success', `Подпись «${file.name}» успешно загружена`);
      await loadSettings();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка загрузки подписи');
    } finally {
      setSigUploading(false);
    }
  };

  const handleDeleteSig = async () => {
    if (!window.confirm('Удалить факсимиле подписи руководителя?')) return;
    try {
      await api.deleteFacsimile('signature');
      setSigPreview(null);
      onNotify?.('info', 'Подпись удалена');
      await loadSettings();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления факсимиле');
    }
  };

  if (loading) {
    return (
      <div className="flex h-full items-center justify-center text-xs text-[var(--text-secondary)]">
        Загрузка параметров системы...
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full bg-[var(--bg-canvas)] rounded-2xl border border-[var(--border-subtle)] overflow-hidden shadow-xs">
      {/* Навигационные вкладки настроек */}
      <div className="px-5 py-3 border-b border-[var(--border-subtle)] flex items-center justify-between gap-4 bg-[var(--bg-surface)]">
        <SegmentedControl
          items={[
            { id: 'company', label: 'Организация и банк', icon: Building2 },
            { id: 'ati', label: 'Биржа ATI.SU', icon: Radio },
            { id: 'facsimile', label: 'Печать и Подпись', icon: FileCheck },
            { id: 'profile', label: 'Профиль и доступ', icon: User },
          ]}
          value={activeTab}
          onChange={(val) => {
            setActiveTab(val as SettingsTab);
            setFeedback(null);
          }}
        />
      </div>

      {/* Оповещение внутри экрана */}
      {feedback && (
        <div
          className={`mx-5 mt-4 p-3 rounded-xl text-xs flex items-center justify-between border ${
            feedback.type === 'success'
              ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20'
              : 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'
          }`}
        >
          <div className="flex items-center gap-2">
            {feedback.type === 'success' ? (
              <CheckCircle2 className="w-4 h-4 shrink-0" />
            ) : (
              <AlertCircle className="w-4 h-4 shrink-0" />
            )}
            <span>{feedback.message}</span>
          </div>
          <button
            onClick={() => setFeedback(null)}
            className="text-xs font-mono font-bold hover:opacity-75 cursor-pointer ml-3 p-0.5 rounded"
          >
            <X className="w-3.5 h-3.5" />
          </button>
        </div>
      )}

      {/* Контент вкладок */}
      <div className="flex-1 overflow-auto p-6 bg-[var(--bg-surface)]">
        {/* ВКЛАДКА 1: ОРГАНИЗАЦИЯ И БАНК */}
        {activeTab === 'company' && (
          <form onSubmit={handleSaveCompany} className="max-w-3xl space-y-5">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-3 border-b border-[var(--border-subtle)]">
              <div>
                <h3 className="text-sm font-semibold text-[var(--text-primary)]">
                  Реквизиты организации
                </h3>
                <p className="text-xs text-[var(--text-secondary)] mt-0.5">
                  Данные автоматически подставляются в договоры-заявки и счета при генерации документов.
                </p>
              </div>
              <Button
                type="button"
                variant="pill"
                size="sm"
                onClick={handleFillSampleCompany}
                className="text-xs gap-1.5 shrink-0 h-8 font-medium"
                title="Подставить типовые тестовые реквизиты"
              >
                <Sparkles className="w-3.5 h-3.5 opacity-70" />
                <span>Типовые данные</span>
              </Button>
            </div>

            {/* Основные поля */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3.5">
              <div className="md:col-span-2">
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  Наименование организации / ИП *
                </label>
                <input
                  type="text"
                  required
                  value={companyForm.name}
                  onChange={(e) => setCompanyForm({ ...companyForm, name: e.target.value })}
                  placeholder="ООО «Логистик Экспресс» или ИП Иванов И.И."
                  className="ds-input w-full"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">ИНН *</label>
                <input
                  type="text"
                  required
                  value={companyForm.inn}
                  onChange={(e) => setCompanyForm({ ...companyForm, inn: e.target.value })}
                  placeholder="7701234567"
                  className="ds-input font-mono w-full"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">ОГРН / ОГРНИП</label>
                <input
                  type="text"
                  value={companyForm.ogrn}
                  onChange={(e) => setCompanyForm({ ...companyForm, ogrn: e.target.value })}
                  placeholder="1157746123456"
                  className="ds-input font-mono w-full"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  Контактный телефон *
                </label>
                <input
                  type="text"
                  required
                  value={companyForm.phone}
                  onChange={(e) => setCompanyForm({ ...companyForm, phone: e.target.value })}
                  placeholder="+7 (495) 123-45-67"
                  className="ds-input w-full"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  Электронная почта (Email)
                </label>
                <input
                  type="email"
                  value={companyForm.email}
                  onChange={(e) => setCompanyForm({ ...companyForm, email: e.target.value })}
                  placeholder="dispatch@company.ru"
                  className="ds-input w-full"
                />
              </div>

              <div className="md:col-span-2">
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  Расчетный счет (20 цифр) *
                </label>
                <input
                  type="text"
                  required
                  value={companyForm.curr_account}
                  onChange={(e) => setCompanyForm({ ...companyForm, curr_account: e.target.value })}
                  placeholder="40702810938000012345"
                  className="ds-input font-mono w-full"
                />
              </div>
            </div>

            {/* Дополнительные реквизиты (аккордеон) */}
            <div className="pt-2">
              <button
                type="button"
                onClick={() => setShowExtraCompany(!showExtraCompany)}
                className="text-xs font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer py-1"
              >
                {showExtraCompany ? <ChevronUp className="w-3.5 h-3.5" /> : <ChevronDown className="w-3.5 h-3.5" />}
                <span>
                  {showExtraCompany
                    ? 'Скрыть расширенные банковские реквизиты'
                    : 'Показать КПП, адрес, БИК банка, руководителя (+6 полей)'}
                </span>
              </button>

              {showExtraCompany && (
                <div className="mt-3 p-4 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-canvas)] space-y-3.5 animate-in fade-in duration-150">
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                    <div>
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">КПП</label>
                      <input
                        type="text"
                        value={companyForm.kpp}
                        onChange={(e) => setCompanyForm({ ...companyForm, kpp: e.target.value })}
                        placeholder="770101001"
                        className="ds-input font-mono w-full"
                      />
                    </div>

                    <div>
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">БИК банка (9 цифр)</label>
                      <input
                        type="text"
                        value={companyForm.bik}
                        onChange={(e) => setCompanyForm({ ...companyForm, bik: e.target.value })}
                        placeholder="044525225"
                        className="ds-input font-mono w-full"
                      />
                    </div>

                    <div className="md:col-span-2">
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">
                        Юридический адрес
                      </label>
                      <input
                        type="text"
                        value={companyForm.address}
                        onChange={(e) => setCompanyForm({ ...companyForm, address: e.target.value })}
                        placeholder="125009, г. Москва, ул. Тверская, д. 10"
                        className="ds-input w-full"
                      />
                    </div>

                    <div>
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">
                        Должность руководителя
                      </label>
                      <input
                        type="text"
                        value={companyForm.director_title}
                        onChange={(e) => setCompanyForm({ ...companyForm, director_title: e.target.value })}
                        placeholder="Генеральный директор / ИП"
                        className="ds-input w-full"
                      />
                    </div>

                    <div>
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">
                        ФИО руководителя
                      </label>
                      <input
                        type="text"
                        value={companyForm.director_name}
                        onChange={(e) => setCompanyForm({ ...companyForm, director_name: e.target.value })}
                        placeholder="Иванов Иван Иванович"
                        className="ds-input w-full"
                      />
                    </div>

                    <div>
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">
                        Действует на основании
                      </label>
                      <input
                        type="text"
                        value={companyForm.basis}
                        onChange={(e) => setCompanyForm({ ...companyForm, basis: e.target.value })}
                        placeholder="Устава или Свидетельства ОГРНИП"
                        className="ds-input w-full"
                      />
                    </div>

                    <div>
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">
                        Наименование банка
                      </label>
                      <input
                        type="text"
                        value={companyForm.bank_name}
                        onChange={(e) => setCompanyForm({ ...companyForm, bank_name: e.target.value })}
                        placeholder="ПАО Сбербанк г. Москва"
                        className="ds-input w-full"
                      />
                    </div>

                    <div className="md:col-span-2">
                      <label className="block text-[11px] font-medium text-[var(--text-secondary)] mb-1">
                        Корреспондентский счет (20 цифр)
                      </label>
                      <input
                        type="text"
                        value={companyForm.corr_account}
                        onChange={(e) => setCompanyForm({ ...companyForm, corr_account: e.target.value })}
                        placeholder="30101810400000000225"
                        className="ds-input font-mono w-full"
                      />
                    </div>
                  </div>
                </div>
              )}
            </div>

            <div className="flex justify-end pt-3 border-t border-[var(--border-subtle)]">
              <Button type="submit" variant="primary" disabled={saving} className="flex items-center gap-2">
                <Save className="w-3.5 h-3.5" />
                <span>{saving ? 'Сохранение...' : 'Сохранить реквизиты'}</span>
              </Button>
            </div>
          </form>
        )}

        {/* ВКЛАДКА 2: БИРЖА ATI.SU */}
        {activeTab === 'ati' && (
          <form onSubmit={handleSaveATI} className="max-w-2xl space-y-6">
            <div>
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-semibold text-[var(--text-primary)]">
                  Подключение к API биржи ATI.SU
                </h3>
                {settings?.ati?.has_token ? (
                  <Badge variant="success" withDot>Токен сохранен</Badge>
                ) : (
                  <Badge variant="warning" withDot>Токен не задан</Badge>
                )}
              </div>
              <p className="text-xs text-[var(--text-secondary)] mt-1">
                Для автоматического мониторинга и клонирования используется официальный API-токен ATI.SU.
              </p>
            </div>

            <div className="space-y-4">
              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  ATI ID (Номер кабинета в АТИ, опционально)
                </label>
                <input
                  type="text"
                  value={atiId}
                  onChange={(e) => setAtiId(e.target.value)}
                  placeholder="Определяется автоматически при подключении токена (напр. 1234567)"
                  className="ds-input font-mono w-full"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  API Token доступа ATI.SU
                </label>
                <div className="relative">
                  <input
                    type={showToken ? 'text' : 'password'}
                    value={atiToken}
                    onChange={(e) => setAtiToken(e.target.value)}
                    placeholder={
                      settings?.ati?.has_token
                        ? '•••••••••••••••••••••••••••••••• (Токен сохранен, введите новый для смены)'
                        : 'Вставьте токен доступа из кабинета ATI.SU'
                    }
                    className="ds-input font-mono w-full pr-10"
                  />
                  <button
                    type="button"
                    onClick={() => setShowToken(!showToken)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-[var(--text-tertiary)] hover:text-[var(--text-primary)] cursor-pointer"
                  >
                    {showToken ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                  </button>
                </div>
                <p className="text-[11px] text-[var(--text-tertiary)] mt-1">
                  Токен выдается в разделе «Интеграция по API» кабинета ATI.SU.
                </p>
              </div>

              <div className="pt-1">
                <label className="flex items-center gap-2 cursor-pointer select-none text-xs text-[var(--text-primary)]">
                  <input
                    type="checkbox"
                    checked={pollingEnabled}
                    onChange={(e) => setPollingEnabled(e.target.checked)}
                    className="w-4 h-4 rounded-sm text-zinc-900 border-[var(--border-subtle)] focus:ring-0 cursor-pointer"
                  />
                  <span>Автоматически опрашивать радары в фоне (каждые 40-180 сек)</span>
                </label>
              </div>
            </div>

            <div className="flex justify-end pt-3 border-t border-[var(--border-subtle)]">
              <Button type="submit" variant="primary" disabled={saving} className="flex items-center gap-2">
                <Save className="w-3.5 h-3.5" />
                <span>{saving ? 'Сохранение...' : 'Сохранить настройки ATI.SU'}</span>
              </Button>
            </div>

            {/* Суточные квоты и лимиты ATI.SU */}
            <div className="mt-8 pt-6 border-t border-[var(--border-subtle)]">
              <div className="flex items-center justify-between mb-3">
                <div className="flex items-center gap-2">
                  <Gauge className="w-4 h-4 text-[var(--text-primary)]" />
                  <h4 className="text-xs font-semibold text-[var(--text-primary)]">
                    Суточные лимиты и квоты ATI.SU
                  </h4>
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {/* 1. Редактирование (5000) */}
                <div className="p-4 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-medium text-xs text-[var(--text-primary)]">
                      Редактирование (PUT /v2/cargos)
                    </span>
                    <span className="font-mono text-xs font-semibold text-[var(--text-primary)]">
                      {dailyQuota?.updates_today || 0} / {dailyQuota?.updates_limit || 5000}
                    </span>
                  </div>
                  <div className="w-full bg-[var(--bg-elevated)] h-2 rounded-full overflow-hidden mb-2">
                    <div
                      className="h-full bg-zinc-400 dark:bg-zinc-300 transition-all duration-300"
                      style={{
                        width: `${Math.min(
                          Math.round(((dailyQuota?.updates_today || 0) / (dailyQuota?.updates_limit || 5000)) * 100),
                          100
                        )}%`,
                      }}
                    />
                  </div>
                  <p className="text-[11px] text-[var(--text-secondary)]">
                    Осталось операций: <strong className="text-[var(--text-primary)] font-mono">{dailyQuota?.updates_remaining ?? (5000 - (dailyQuota?.updates_today || 0))}</strong>
                  </p>
                </div>

                {/* 2. Создание (500) */}
                <div className="p-4 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-medium text-xs text-[var(--text-primary)]">
                      Публикация (POST /v2/cargos)
                    </span>
                    <span className="font-mono text-xs font-semibold text-emerald-600 dark:text-emerald-400">
                      {dailyQuota?.published_today || 0} / {dailyQuota?.daily_limit || 500}
                    </span>
                  </div>
                  <div className="w-full bg-[var(--bg-elevated)] h-2 rounded-full overflow-hidden mb-2">
                    <div
                      className="h-full bg-emerald-500 transition-all duration-300"
                      style={{
                        width: `${Math.min(
                          Math.round(((dailyQuota?.published_today || 0) / (dailyQuota?.daily_limit || 500)) * 100),
                          100
                        )}%`,
                      }}
                    />
                  </div>
                  <p className="text-[11px] text-[var(--text-secondary)]">
                    Осталось публикаций: <strong className="text-emerald-600 dark:text-emerald-400 font-mono">{dailyQuota?.remaining ?? (500 - (dailyQuota?.published_today || 0))}</strong>
                  </p>
                </div>
              </div>

              <div className="mt-3 flex items-center justify-between text-[11px] text-[var(--text-secondary)] bg-[var(--bg-canvas)] p-3 rounded-xl border border-[var(--border-subtle)]">
                <span className="flex items-center gap-1.5">
                  <Clock className="w-3.5 h-3.5 opacity-70" />
                  Суточный сброс лимитов биржи: <strong>00:00 UTC</strong> (автоматически)
                </span>
                <span className="text-[var(--text-tertiary)]">
                  Счетчики сохраняются в SQLite doclogista.db
                </span>
              </div>
            </div>
          </form>
        )}

        {/* ВКЛАДКА 3: ПЕЧАТЬ И ФАКСИМИЛЕ */}
        {activeTab === 'facsimile' && (
          <div className="max-w-3xl space-y-6">
            <div>
              <h3 className="text-sm font-semibold text-[var(--text-primary)]">
                Печать и факсимиле подписи
              </h3>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">
                Загрузите изображение синей печати и подписи руководителя (PNG на прозрачном фоне).
                DocLogista будет автоматически вшивать их в PDF и DOCX документы при генерации.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              {/* Печать */}
              <div className="p-4 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-canvas)] flex flex-col justify-between">
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <h4 className="text-xs font-semibold text-[var(--text-primary)]">
                      Синяя печать организации
                    </h4>
                    {settings?.facsimiles.has_stamp || stampPreview ? (
                      <Badge variant="success" withDot>Загружена</Badge>
                    ) : (
                      <Badge variant="neutral">Отсутствует</Badge>
                    )}
                  </div>
                  <p className="text-[11px] text-[var(--text-tertiary)] mb-3">
                    Рекомендуется PNG с прозрачным фоном (размер до 600x600 px).
                  </p>

                  {/* Блок предпросмотра печати */}
                  {settings?.facsimiles.has_stamp || stampPreview ? (
                    <div className="space-y-2 mb-4">
                      <div className="relative h-32 w-full rounded-lg border border-[var(--border-subtle)] flex items-center justify-center p-2 bg-[var(--bg-surface)] overflow-hidden">
                        <img
                          src={stampPreview || api.getFacsimileUrl('stamp')}
                          alt="Печать организации"
                          className="max-h-full max-w-full object-contain filter drop-shadow-sm"
                          onError={(e) => {
                            (e.target as HTMLElement).style.display = 'none';
                          }}
                        />
                      </div>
                      {settings?.facsimiles.stamp_filename && (
                        <div className="text-[10px] font-mono text-[var(--text-tertiary)] truncate">
                          Файл: {settings.facsimiles.stamp_filename}
                        </div>
                      )}
                    </div>
                  ) : (
                    <div className="h-32 mb-4 rounded-lg border border-dashed border-[var(--border-subtle)] flex flex-col items-center justify-center text-[var(--text-tertiary)] text-xs gap-1.5 p-3 text-center">
                      <ImageIcon className="w-6 h-6 opacity-60" />
                      <span>Печать не загружена</span>
                    </div>
                  )}
                </div>

                <div className="flex items-center gap-2">
                  <label className="flex-1 inline-flex items-center justify-center gap-1.5 h-8 px-3 rounded-full text-xs font-medium bg-[var(--bg-surface)] text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] border border-[var(--border-subtle)] cursor-pointer transition-colors">
                    <Upload className="w-3.5 h-3.5 opacity-80" />
                    <span>
                      {stampUploading
                        ? 'Загрузка...'
                        : settings?.facsimiles.has_stamp || stampPreview
                        ? 'Заменить печать'
                        : 'Загрузить PNG'}
                    </span>
                    <input
                      type="file"
                      accept="image/png,image/jpeg"
                      onChange={handleStampUpload}
                      disabled={stampUploading}
                      className="hidden"
                    />
                  </label>

                  {(settings?.facsimiles.has_stamp || stampPreview) && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={handleDeleteStamp}
                      title="Удалить печать"
                      className="h-8 w-8 p-0 text-[var(--text-tertiary)] hover:text-red-500 rounded-full"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </Button>
                  )}
                </div>
              </div>

              {/* Подпись руководителя */}
              <div className="p-4 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-canvas)] flex flex-col justify-between">
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <h4 className="text-xs font-semibold text-[var(--text-primary)]">
                      Факсимиле подписи руководителя
                    </h4>
                    {settings?.facsimiles.has_signature || sigPreview ? (
                      <Badge variant="success" withDot>Загружена</Badge>
                    ) : (
                      <Badge variant="neutral">Отсутствует</Badge>
                    )}
                  </div>
                  <p className="text-[11px] text-[var(--text-tertiary)] mb-3">
                    Рекомендуется PNG с прозрачным фоном черной или синей ручкой.
                  </p>

                  {/* Блок предпросмотра подписи */}
                  {settings?.facsimiles.has_signature || sigPreview ? (
                    <div className="space-y-2 mb-4">
                      <div className="relative h-32 w-full rounded-lg border border-[var(--border-subtle)] flex items-center justify-center p-2 bg-[var(--bg-surface)] overflow-hidden">
                        <img
                          src={sigPreview || api.getFacsimileUrl('signature')}
                          alt="Факсимиле подписи"
                          className="max-h-full max-w-full object-contain filter drop-shadow-sm"
                          onError={(e) => {
                            (e.target as HTMLElement).style.display = 'none';
                          }}
                        />
                      </div>
                      {settings?.facsimiles.signature_filename && (
                        <div className="text-[10px] font-mono text-[var(--text-tertiary)] truncate">
                          Файл: {settings.facsimiles.signature_filename}
                        </div>
                      )}
                    </div>
                  ) : (
                    <div className="h-32 mb-4 rounded-lg border border-dashed border-[var(--border-subtle)] flex flex-col items-center justify-center text-[var(--text-tertiary)] text-xs gap-1.5 p-3 text-center">
                      <ImageIcon className="w-6 h-6 opacity-60" />
                      <span>Подпись не загружена</span>
                    </div>
                  )}
                </div>

                <div className="flex items-center gap-2">
                  <label className="flex-1 inline-flex items-center justify-center gap-1.5 h-8 px-3 rounded-full text-xs font-medium bg-[var(--bg-surface)] text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] border border-[var(--border-subtle)] cursor-pointer transition-colors">
                    <Upload className="w-3.5 h-3.5 opacity-80" />
                    <span>
                      {sigUploading
                        ? 'Загрузка...'
                        : settings?.facsimiles.has_signature || sigPreview
                        ? 'Заменить подпись'
                        : 'Загрузить PNG'}
                    </span>
                    <input
                      type="file"
                      accept="image/png,image/jpeg"
                      onChange={handleSigUpload}
                      disabled={sigUploading}
                      className="hidden"
                    />
                  </label>

                  {(settings?.facsimiles.has_signature || sigPreview) && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={handleDeleteSig}
                      title="Удалить подпись"
                      className="h-8 w-8 p-0 text-[var(--text-tertiary)] hover:text-red-500 rounded-full"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </Button>
                  )}
                </div>
              </div>
            </div>

            <div className="p-3.5 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] text-xs text-[var(--text-secondary)] flex items-start gap-2.5">
              <Lock className="w-4 h-4 shrink-0 mt-0.5 opacity-70" />
              <div>
                <p className="font-semibold text-[var(--text-primary)]">Изоляция факсимиле:</p>
                <p className="mt-0.5 text-[11px] text-[var(--text-secondary)]">
                  Печати и подписи вшиваются в документы исключительно сервером при формировании PDF/DOCX и защищены от несанкционированного скачивания.
                </p>
              </div>
            </div>
          </div>
        )}

        {/* ВКЛАДКА 4: ПРОФИЛЬ И БЕЗОПАСНОСТЬ */}
        {activeTab === 'profile' && (
          <form onSubmit={handleSaveProfile} className="max-w-xl space-y-6">
            <div>
              <h3 className="text-sm font-semibold text-[var(--text-primary)]">
                Учетная запись и безопасность
              </h3>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">
                Управление контактными данными и смена пароля доступа к защищенному кабинету.
              </p>
            </div>

            <div className="space-y-4">
              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  ФИО пользователя *
                </label>
                <input
                  type="text"
                  required
                  value={fullName}
                  onChange={(e) => setFullName(e.target.value)}
                  placeholder="Иванов Иван Иванович"
                  className="ds-input w-full"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                  Рабочий Email (Логин) *
                </label>
                <input
                  type="email"
                  required
                  value={userEmail}
                  onChange={(e) => setUserEmail(e.target.value)}
                  placeholder="dispatcher@company.ru"
                  className="ds-input w-full"
                />
              </div>

              <div className="pt-3 border-t border-[var(--border-subtle)]">
                <h4 className="text-xs font-semibold text-[var(--text-primary)] mb-3 flex items-center gap-1.5">
                  <KeyRound className="w-3.5 h-3.5 opacity-70" /> Смена пароля
                </h4>
                <div className="space-y-3">
                  <div>
                    <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                      Новый пароль (оставьте пустым, если не меняется)
                    </label>
                    <input
                      type="password"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      placeholder="Минимум 6 символов"
                      className="ds-input font-mono w-full"
                    />
                  </div>

                  <div>
                    <label className="block text-xs font-medium text-[var(--text-primary)] mb-1">
                      Подтверждение нового пароля
                    </label>
                    <input
                      type="password"
                      value={confirmPassword}
                      onChange={(e) => setConfirmPassword(e.target.value)}
                      placeholder="Повторите новый пароль"
                      className="ds-input font-mono w-full"
                    />
                  </div>
                </div>
              </div>

              <div className="p-3.5 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] text-xs text-[var(--text-secondary)]">
                <div className="flex items-center gap-1.5 font-semibold text-[var(--text-primary)]">
                  <Shield className="w-3.5 h-3.5 text-emerald-500" /> Активная сессия (Single Active Session)
                </div>
                <p className="mt-0.5 text-[11px] text-[var(--text-secondary)]">
                  При входе с другого устройства текущая сессия завершается автоматически для предотвращения утечки данных.
                </p>
              </div>
            </div>

            <div className="flex justify-end pt-3 border-t border-[var(--border-subtle)]">
              <Button type="submit" variant="primary" disabled={saving} className="flex items-center gap-2">
                <Save className="w-3.5 h-3.5" />
                <span>{saving ? 'Сохранение...' : 'Обновить профиль'}</span>
              </Button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
};
