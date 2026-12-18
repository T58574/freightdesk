import React, { useState, useEffect, useCallback, useMemo } from 'react';
import { api } from '../../lib/api';
import type { ATIOrder, Driver, Vehicle, ClonedLoadLink, ManagerConfig } from '../../types';
import { Button } from '../ui/Button';
import { SearchInput } from '../ui/SearchInput';
import { EmptyState } from '../ui/EmptyState';
import { OrderCard } from './OrderCard';
import {
  Calendar,
  Search,
  X,
  RotateCcw,
  Trash2,
  Archive,
  Users,
  User,
  ChevronDown,
  ChevronUp,
  Sparkles,
  Settings,
} from 'lucide-react';

export interface OrdersFeedProps {
  orders: ATIOrder[];
  drivers?: Driver[];
  vehicles?: Vehicle[];
  searchQuery: string;
  onSearchChange?: (query: string) => void;
  onSelectOrder: (order: ATIOrder) => void;
  onGenerateDoc: (order: ATIOrder) => void;
  onStealthClone: (order: ATIOrder) => void;
  onViewResponses?: (order: ATIOrder) => void;
  isLoading?: boolean;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const OrdersFeed: React.FC<OrdersFeedProps> = ({
  orders,
  drivers: _drivers,
  vehicles: _vehicles,
  searchQuery,
  onSearchChange,
  onSelectOrder,
  onGenerateDoc,
  onStealthClone,
  onViewResponses,
  isLoading: _isLoading = false,
  onNotify,
}) => {
  const [localSearch, setLocalSearch] = useState<string>('');
  const effectiveSearch = onSearchChange ? searchQuery : (searchQuery || localSearch);

  const handleSearchChange = (val: string) => {
    if (onSearchChange) {
      onSearchChange(val);
    } else {
      setLocalSearch(val);
    }
  };

  const [statusFilter, setStatusFilter] = useState<string>('all');

  // Динамические менеджеры / логисты (хранятся централизованно в SQLite doclogista.db)
  const [managers, setManagers] = useState<ManagerConfig[]>([]);
  const [managerFilter, setManagerFilter] = useState<string>('all');
  const [manageManagersOpen, setManageManagersOpen] = useState<boolean>(false);
  const [newMgrName, setNewMgrName] = useState<string>('');
  const [newMgrKeyword, setNewMgrKeyword] = useState<string>('');
  const [newMgrContactId, setNewMgrContactId] = useState<string>('');

  const [sortBy, setSortBy] = useState<'updated' | 'loading' | 'margin' | 'rate'>('updated');
  const [clonedLinks, setClonedLinks] = useState<ClonedLoadLink[]>([]);
  const [collapsedOrders, setCollapsedOrders] = useState<Record<string, boolean>>({});
  const [allCollapsed, setAllCollapsed] = useState<boolean>(false);

  // Загрузка менеджеров из БД при монтировании компонента
  useEffect(() => {
    let isMounted = true;
    api.getDeskManagers()
      .then((res) => {
        if (isMounted && res.success && Array.isArray(res.managers) && res.managers.length > 0) {
          setManagers(res.managers);
          setManagerFilter((prev) => (prev === 'all' ? res.managers[0]?.id || 'all' : prev));
        }
      })
      .catch((err) => {
        console.error('Ошибка загрузки менеджеров из БД:', err);
      });
    return () => {
      isMounted = false;
    };
  }, []);

  const saveManagers = async (newManagers: ManagerConfig[]) => {
    setManagers(newManagers);
    try {
      await api.saveDeskManagers(newManagers);
      onNotify?.('success', 'Список ответственных логистов сохранён в базе данных');
    } catch (err: any) {
      console.error('Ошибка сохранения списка менеджеров в БД:', err);
      onNotify?.('error', 'Ошибка сохранения списка менеджеров: ' + (err.message || ''));
    }
  };

  const handleAddManager = (e: React.FormEvent) => {
    e.preventDefault();
    if (!newMgrName.trim()) return;
    const newId = `mgr_${Date.now()}`;
    const updated: ManagerConfig[] = [
      ...managers,
      {
        id: newId,
        name: newMgrName.trim(),
        keyword: newMgrKeyword.trim() || newMgrName.trim().toLowerCase(),
        contactId: newMgrContactId.trim(),
      },
    ];
    saveManagers(updated);
    setNewMgrName('');
    setNewMgrKeyword('');
    setNewMgrContactId('');
  };

  const handleDeleteManager = (id: string) => {
    if (managers.length <= 1) {
      onNotify?.('error', 'Должен оставаться хотя бы один менеджер');
      return;
    }
    const updated = managers.filter((m) => m.id !== id);
    saveManagers(updated);
    if (managerFilter === id) {
      setManagerFilter(updated[0]?.id || 'all');
    }
  };

  // Состояние архивных заявок биржи ATI.SU
  const [unpublishedLoads, setUnpublishedLoads] = useState<any[]>([]);
  const [isRestoringLoad, setIsRestoringLoad] = useState<string | null>(null);

  // Быстрые заметки и CRM-статусы
  const [quickNotesMap, setQuickNotesMap] = useState<Record<string, { notes: string; crm_status: string }>>({});

  // Модалка быстрой заметки
  const [editingNoteOrder, setEditingNoteOrder] = useState<ATIOrder | null>(null);
  const [noteText, setNoteText] = useState<string>('');
  const [noteStatus, setNoteStatus] = useState<string>('В работе');
  const [isSavingNote, setIsSavingNote] = useState<boolean>(false);

  // Модалка отправки КП перевозчику
  const [emailModalOrder, setEmailModalOrder] = useState<ATIOrder | null>(null);
  const [emailForm, setEmailForm] = useState({
    carrierEmail: '',
    carrierATI: '',
    subject: '',
    body: '',
  });
  const [isSendingEmail, setIsSendingEmail] = useState<boolean>(false);

  // Результаты сканирования конкурентов
  const [competitorModal, setCompetitorModal] = useState<{ open: boolean; message: string; competitors: any[] }>({
    open: false,
    message: '',
    competitors: [],
  });

  const loadUnpublished = useCallback(async () => {
    try {
      const res = await api.getDeskUnpublishedLoads();
      if (res.success && res.loads) {
        setUnpublishedLoads(res.loads);
      }
    } catch {
      // fallback
    }
  }, []);

  const loadLinks = useCallback(async () => {
    try {
      const res = await api.getDeskLinks();
      if (res.success && res.links) {
        setClonedLinks(res.links);
      }
    } catch {
      // fallback
    }
  }, []);

  useEffect(() => {
    void loadUnpublished();
    void loadLinks();
  }, [loadUnpublished, loadLinks]);

  // Загрузка заметок для заявок без N+1 каскадов
  useEffect(() => {
    const loadNotesForOrders = async () => {
      try {
        const res = await api.getAllDeskQuickNotes();
        if (res.success && res.notes) {
          const map: Record<string, { notes: string; crm_status: string }> = {};
          for (const [key, val] of Object.entries(res.notes)) {
            map[key] = { notes: val.notes, crm_status: val.crm_status || 'В работе' };
          }
          for (const order of orders) {
            const found = res.notes[order.id] || res.notes[order.ati_order_id] || res.notes[order.order_number];
            if (found) {
              map[order.id] = { notes: found.notes, crm_status: found.crm_status || 'В работе' };
            }
          }
          setQuickNotesMap(map);
        }
      } catch {
        // fallback
      }
    };
    void loadNotesForOrders();
  }, [orders]);

  const handleRestoreLoad = async (loadId: string) => {
    setIsRestoringLoad(loadId);
    try {
      const res = await api.restoreDeskUnpublishedLoads([loadId]);
      onNotify?.('success', res.message || `Заявка #${loadId} восстановлена на торги ATI.SU`);
      await loadUnpublished();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка восстановления заявки');
    } finally {
      setIsRestoringLoad(null);
    }
  };

  const handleDeleteUnpublished = async (loadId: string) => {
    if (!window.confirm(`Удалить заявку #${loadId} из архива ATI.SU?`)) return;
    try {
      const res = await api.deleteDeskUnpublishedLoad(loadId);
      onNotify?.('success', res.message || 'Заявка удалена из архива');
      await loadUnpublished();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления из архива');
    }
  };

  const handleAcceptDonor = async (ourLoadId: string) => {
    try {
      const res = await api.acceptDeskDonorChanges(ourLoadId);
      onNotify?.('success', res.message || 'Изменения донора применены к нашей заявке');
      await loadLinks();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка принятия изменений донора');
    }
  };

  const handleDismissDonor = async (ourLoadId: string) => {
    try {
      const res = await api.dismissDeskDonorChanges(ourLoadId);
      onNotify?.('info', res.message || 'Уведомление об изменении донора скрыто');
      await loadLinks();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка');
    }
  };

  const handleShiftDates = async () => {
    try {
      const res = await api.shiftDeskExpiredDates();
      onNotify?.('success', res.message || 'Проверка просроченных дат выполнена');
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка сдвига дат');
    }
  };

  const handleScanCompetitors = async (loadId?: string) => {
    try {
      const res = await api.scanDeskCompetitors(loadId);
      setCompetitorModal({
        open: true,
        message: res.message || 'Сканирование конкурентов завершено',
        competitors: res.competitors || [],
      });
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка сканирования конкурентов');
    }
  };

  const handleOpenEditNote = (order: ATIOrder) => {
    const current = quickNotesMap[order.id] || { notes: '', crm_status: 'В работе' };
    setEditingNoteOrder(order);
    setNoteText(current.notes);
    setNoteStatus(current.crm_status || 'В работе');
  };

  const handleSaveNote = async () => {
    if (!editingNoteOrder) return;
    setIsSavingNote(true);
    try {
      await api.saveDeskQuickNotes(editingNoteOrder.id, noteText, noteStatus);
      setQuickNotesMap((prev) => ({
        ...prev,
        [editingNoteOrder.id]: { notes: noteText, crm_status: noteStatus },
      }));
      onNotify?.('success', 'Заметка и статус CRM обновлены');
      setEditingNoteOrder(null);
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка сохранения заметки');
    } finally {
      setIsSavingNote(false);
    }
  };

  const handleInlineNoteBlur = async (orderId: string, text: string) => {
    try {
      const current = quickNotesMap[orderId] || { notes: '', crm_status: 'В работе' };
      if (current.notes === text) return;
      await api.saveDeskQuickNotes(orderId, text, current.crm_status || 'В работе');
      setQuickNotesMap((prev) => ({
        ...prev,
        [orderId]: { notes: text, crm_status: current.crm_status || 'В работе' },
      }));
    } catch {
      // quiet save
    }
  };

  const handleAddQuickTag = async (orderId: string, tag: string) => {
    const current = quickNotesMap[orderId]?.notes || '';
    const updated = current ? `${tag}: ${current}` : `${tag}: `;
    setQuickNotesMap((prev) => ({
      ...prev,
      [orderId]: { notes: updated, crm_status: prev[orderId]?.crm_status || 'В работе' },
    }));
    await handleInlineNoteBlur(orderId, updated);
  };

  const handleOpenEmailModal = (order: ATIOrder) => {
    setEmailModalOrder(order);
    const rateStr = order.rate_nds
      ? `${order.rate_nds.toLocaleString('ru-RU')} ₽ с НДС`
      : order.rate_nonds
      ? `${order.rate_nonds.toLocaleString('ru-RU')} ₽ без НДС`
      : 'по согласованию';

    setEmailForm({
      carrierEmail: '',
      carrierATI: '',
      subject: `Предложение по загрузке ${order.route_from} ➔ ${order.route_to} (${rateStr})`,
      body: `Добрый день!\n\nПредлагаем рейс по маршруту:\nОткуда: ${order.route_from}\nКуда: ${order.route_to}\nГруз: ${order.cargo_info}\nСтавка: ${rateStr}\nРасстояние: ~${order.distance_km} км.\n\nПросим уточнить готовность машины к погрузке.`,
    });
  };

  const handleSendEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!emailModalOrder || !emailForm.carrierEmail) return;

    setIsSendingEmail(true);
    try {
      const res = await api.sendDeskCarrierEmail({
        load_id: emailModalOrder.id,
        load_number: emailModalOrder.order_number,
        carrier_ati_id: emailForm.carrierATI,
        carrier_email: emailForm.carrierEmail,
        subject: emailForm.subject,
        body: emailForm.body,
      });
      onNotify?.('success', res.message || 'КП успешно отправлено перевозчику');
      setEmailModalOrder(null);
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка отправки email');
    } finally {
      setIsSendingEmail(false);
    }
  };

  const toggleOrderCollapse = (orderId: string) => {
    setCollapsedOrders((prev) => ({
      ...prev,
      [orderId]: !prev[orderId],
    }));
  };

  const handleToggleAllCollapse = () => {
    const nextState = !allCollapsed;
    setAllCollapsed(nextState);
    const updated: Record<string, boolean> = {};
    for (const o of orders) {
      updated[o.id] = nextState;
    }
    setCollapsedOrders(updated);
  };

  // Парсер уведомления об изменении донора
  const parseDonorNotice = (raw?: string): string[] => {
    if (!raw) return [];
    const trimmed = raw.trim();
    let notices: string[] = [trimmed];
    if (trimmed.startsWith('[') && trimmed.endsWith(']')) {
      try {
        const arr = JSON.parse(trimmed);
        if (Array.isArray(arr)) notices = arr.map(String);
      } catch {
        // fallback
      }
    }
    // Очищаем сырые эмодзи из текста и убираем лишние пробелы/тире в начале
    return notices.map((n) =>
      n
        .replace(/[\u{1F300}-\u{1F9FF}]|[\u2600-\u27BF]/gu, '')
        .replace(/^[\s•\-–—]+/, '')
        .trim()
    );
  };

  // Динамическая группировка заявок по логистам (с приоритетом явного закрепления assigned_load_ids)
  const managerOrdersMap = useMemo(() => {
    const map: Record<string, ATIOrder[]> = {};
    for (const mgr of managers) {
      map[mgr.id] = [];
    }

    for (const order of orders) {
      let matched = false;
      const shipper = (order.shipper_info || '').toLowerCase();
      const notes = (quickNotesMap[order.id]?.notes || '').toLowerCase();

      // 1. Приоритет: прямое закрепление в SQLite БД
      for (const mgr of managers) {
        const assigned = mgr.assigned_load_ids || [];
        if (
          assigned.includes(order.id) ||
          assigned.includes(order.ati_order_id) ||
          assigned.includes(order.order_number)
        ) {
          map[mgr.id].push(order);
          matched = true;
          break;
        }
      }

      // 2. Вторичный поиск по ключевым словам и контакту ATI
      if (!matched) {
        for (const mgr of managers) {
          const kw = mgr.keyword?.toLowerCase().trim();
          const cid = mgr.contactId?.trim();
          if (
            (kw && (shipper.includes(kw) || notes.includes(kw))) ||
            (cid && (shipper.includes(`id:${cid}`) || shipper.includes(`#${cid}`)))
          ) {
            map[mgr.id].push(order);
            matched = true;
            break;
          }
        }
      }

      // Если заявка явно не подошла ни под одного логиста, относим к первому по умолчанию
      if (!matched && managers.length > 0) {
        map[managers[0].id].push(order);
      }
    }
    return map;
  }, [managers, orders, quickNotesMap]);

  // Определение текущего ответственного сотрудника для заявки
  const getAssignedManager = useCallback(
    (order: ATIOrder): ManagerConfig | null => {
      for (const m of managers) {
        const assigned = m.assigned_load_ids || [];
        if (
          assigned.includes(order.id) ||
          assigned.includes(order.ati_order_id) ||
          assigned.includes(order.order_number)
        ) {
          return m;
        }
      }
      const shipper = (order.shipper_info || '').toLowerCase();
      const notes = (quickNotesMap[order.id]?.notes || '').toLowerCase();
      for (const m of managers) {
        const kw = m.keyword?.toLowerCase().trim();
        const cid = m.contactId?.trim();
        if (
          (kw && (shipper.includes(kw) || notes.includes(kw))) ||
          (cid && (shipper.includes(`id:${cid}`) || shipper.includes(`#${cid}`)))
        ) {
          return m;
        }
      }
      return managers[0] || null;
    },
    [managers, quickNotesMap]
  );

  // Быстрое переназначение заявки на другого логиста
  const handleQuickAssign = async (orderId: string, managerId: string) => {
    try {
      const res = await api.assignLoadToManager(managerId, orderId);
      if (res.success && Array.isArray(res.managers)) {
        setManagers(res.managers);
        onNotify?.('success', res.message || `Заявка закреплена за сотрудником: ${res.assigned_name}`);
      }
    } catch (err: any) {
      onNotify?.('error', 'Ошибка назначения: ' + (err.message || ''));
    }
  };

  const baseOrders = useMemo(() => {
    if (managerFilter === 'all') return orders;
    return managerOrdersMap[managerFilter] || orders;
  }, [managerFilter, managerOrdersMap, orders]);

  // Фильтрация и сортировка
  const filteredOrders = useMemo(() => {
    const q = effectiveSearch.toLowerCase().trim();
    let result = baseOrders.filter((o) => {
      const matchSearch =
        !q ||
        o.order_number.toLowerCase().includes(q) ||
        o.route_from.toLowerCase().includes(q) ||
        o.route_to.toLowerCase().includes(q) ||
        o.cargo_info.toLowerCase().includes(q) ||
        o.shipper_info.toLowerCase().includes(q);

      if (!matchSearch) return false;
      if (statusFilter === 'all') return true;
      if (statusFilter === 'clones')
        return Boolean(o.donor_load_id || clonedLinks.some((l) => l.our_load_id === o.id || l.our_load_number === o.order_number));
      if (statusFilter === 'changed_donors') {
        const link = clonedLinks.find((l) => l.our_load_id === o.id || l.our_load_number === o.order_number);
        return Boolean(link && link.donor_is_changed);
      }
      return o.status === statusFilter;
    });

    // Сортировка
    return result.sort((a, b) => {
      if (sortBy === 'margin') {
        return (b.margin_rub || 0) - (a.margin_rub || 0);
      }
      if (sortBy === 'rate') {
        return (b.rate_nds || b.rate_nonds || 0) - (a.rate_nds || a.rate_nonds || 0);
      }
      if (sortBy === 'loading') {
        return (b.distance_km || 0) - (a.distance_km || 0);
      }
      return (b.order_number || '').localeCompare(a.order_number || '');
    });
  }, [baseOrders, effectiveSearch, statusFilter, clonedLinks, sortBy]);

  const changedDonorsCount = clonedLinks.filter((l) => l.donor_is_changed).length;

  return (
    <div className="flex flex-col h-full bg-[var(--bg-canvas)] rounded-2xl border border-[var(--border-subtle)] overflow-hidden shadow-xs">
      {/* 1. Верхний бар логистов и быстрых действий */}
      <div className="px-5 py-3 border-b border-[var(--border-subtle)] bg-[var(--bg-surface)] flex flex-wrap items-center justify-between gap-3">
        {/* Заголовок и вкладки логистов в капсульном стиле */}
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2">
            <h2 className="text-sm font-semibold text-[var(--text-primary)]">
              Заявки
            </h2>
            <span className="font-mono text-xs px-2.5 py-0.5 rounded-full bg-[var(--bg-elevated)] text-[var(--text-secondary)] font-medium border border-[var(--border-subtle)]">
              {filteredOrders.length}
            </span>
          </div>

          <div className="inline-flex items-center rounded-full bg-[var(--bg-canvas)] p-1 gap-1 border border-[var(--border-subtle)]">
            {managers.map((mgr) => {
              const count = (managerOrdersMap[mgr.id] || []).length;
              const isActive = managerFilter === mgr.id;
              return (
                <button
                  key={mgr.id}
                  onClick={() => setManagerFilter(mgr.id)}
                  className={`px-3 py-1 rounded-full text-xs font-medium flex items-center gap-1.5 transition-all cursor-pointer ${
                    isActive
                      ? 'bg-zinc-100 text-zinc-950 dark:bg-zinc-200 dark:text-zinc-950 font-semibold shadow-xs'
                      : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]'
                  }`}
                >
                  <User className="w-3.5 h-3.5 opacity-80" />
                  <span>{mgr.name} ({count})</span>
                </button>
              );
            })}

            <button
              onClick={() => setManagerFilter('all')}
              className={`px-3 py-1 rounded-full text-xs font-medium flex items-center gap-1.5 transition-all cursor-pointer ${
                managerFilter === 'all'
                  ? 'bg-zinc-100 text-zinc-950 dark:bg-zinc-200 dark:text-zinc-950 font-semibold shadow-xs'
                  : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]'
              }`}
            >
              <Users className="w-3.5 h-3.5 opacity-80" />
              <span>Все ({orders.length})</span>
            </button>

            <button
              onClick={() => setManageManagersOpen(true)}
              title="Настройка логистов и менеджеров (добавить, переименовать, удалить)"
              className="p-1 rounded-full text-[var(--text-tertiary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition-colors ml-0.5 cursor-pointer"
            >
              <Settings className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        {/* Действия тулбара */}
        <div className="flex items-center gap-2">
          <Button
            size="sm"
            variant="pill"
            onClick={handleToggleAllCollapse}
            className="h-8 text-xs font-medium"
            title="Свернуть или развернуть все карточки заявок"
          >
            {allCollapsed ? (
              <>
                <ChevronDown className="w-3.5 h-3.5 mr-1 text-[var(--text-secondary)]" /> Развернуть все
              </>
            ) : (
              <>
                <ChevronUp className="w-3.5 h-3.5 mr-1 text-[var(--text-secondary)]" /> Свернуть все
              </>
            )}
          </Button>

          <Button
            size="sm"
            variant="pill"
            onClick={() => handleScanCompetitors()}
            title="Поиск конкурирующих предложений и дубликатов на бирже ATI"
            className="h-8 text-xs font-medium"
          >
            <Sparkles className="w-3.5 h-3.5 mr-1 text-[var(--text-secondary)]" />
            Проверить конкурентов
          </Button>

          <Button
            size="sm"
            variant="pill"
            onClick={handleShiftDates}
            title="Сдвинуть дату погрузки просроченных грузов на бирже на завтра"
            className="h-8 text-xs font-medium"
          >
            <Calendar className="w-3.5 h-3.5 mr-1 text-[var(--text-secondary)]" />
            Сдвинуть даты ({orders.length})
          </Button>
        </div>
      </div>

      {/* 2. Строка фильтров, поиска и сортировки */}
      <div className="px-5 py-2.5 bg-[var(--bg-surface)] border-b border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-3 text-xs">
        {/* Поисковое поле */}
        <div className="flex-1 min-w-[260px] max-w-lg">
          <SearchInput
            value={effectiveSearch}
            onChangeValue={handleSearchChange}
            placeholder="Поиск по городу, маршруту, грузу, № заявки..."
          />
        </div>

        {/* Сортировка и фильтры по статусу */}
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-1.5">
            <span className="text-[var(--text-secondary)] text-[11px] font-medium">Сортировка:</span>
            <select
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value as any)}
              className="ds-input py-1 text-xs cursor-pointer"
            >
              <option value="updated">По дате изменения (сначала свежие)</option>
              <option value="loading">По расстоянию маршрута</option>
              <option value="margin">По максимальной марже</option>
              <option value="rate">По ставке заказчика</option>
            </select>
          </div>

          <div className="flex items-center gap-1.5">
            <span className="text-[var(--text-secondary)] text-[11px] font-medium">Статус:</span>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="ds-input py-1 text-xs cursor-pointer"
            >
              <option value="all">Все заявки</option>
              <option value="new">Новые</option>
              <option value="clones">Связки с донором</option>
              <option value="changed_donors">Изменения донора ({changedDonorsCount})</option>
              <option value="archive">Архив биржи ATI ({unpublishedLoads.length})</option>
            </select>
          </div>

          <div className="text-[11px] font-mono text-[var(--text-secondary)]">
            Показано: {filteredOrders.length} из {orders.length}
          </div>
        </div>
      </div>

      {/* 3. Основная лента заявок (Карточный вид или Таблица) */}
      <div className="flex-1 overflow-auto p-4 space-y-3.5">
        {statusFilter === 'archive' ? (
          /* АРХИВ ГРУЗОВ ИЗ ATI.SU */
          unpublishedLoads.length === 0 ? (
            <EmptyState
              icon={Archive}
              title="В архиве биржи ATI.SU нет заявок"
              description="Сюда автоматически попадают снятые или истекшие заявки"
              className="py-16"
            />
          ) : (
            <table className="w-full text-left border-collapse text-xs bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] overflow-hidden">
              <thead className="bg-[#F4F5F6] dark:bg-[#16181B] text-[11px] font-semibold text-[#64748B] dark:text-[#94A3B8] uppercase border-b border-[#E5E7EB] dark:border-[#2E333D]">
                <tr>
                  <th className="py-2.5 px-3">Номер / ATI ID</th>
                  <th className="py-2.5 px-3">Маршрут</th>
                  <th className="py-2.5 px-3">Груз</th>
                  <th className="py-2.5 px-3">Ставка</th>
                  <th className="py-2.5 px-3 text-right">Действие</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#E5E7EB] dark:divide-[#2E333D]">
                {unpublishedLoads.map((item, idx) => (
                  <tr key={idx} className="hover:bg-amber-50/50 dark:hover:bg-amber-950/20">
                    <td className="py-2 px-3 font-mono font-bold">{item.loadNumber || item.id}</td>
                    <td className="py-2 px-3">
                      {item.loading?.location?.city || item.route_from} ➔ {item.unloading?.location?.city || item.route_to}
                    </td>
                    <td className="py-2 px-3">{item.load?.cargoType || item.cargo_info || 'Груз'}</td>
                    <td className="py-2 px-3 font-mono text-emerald-600 font-bold">
                      {item.rate?.priceNds ? `${item.rate.priceNds.toLocaleString('ru-RU')} ₽` : 'Без ставки'}
                    </td>
                    <td className="py-2 px-3 text-right">
                      <div className="flex items-center justify-end gap-1.5">
                        <Button
                          size="sm"
                          variant="primary"
                          onClick={() => handleRestoreLoad(item.id)}
                          disabled={isRestoringLoad === item.id}
                          className="h-7 text-xs"
                        >
                          <RotateCcw className="w-3.5 h-3.5 mr-1" />
                          На торги
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => handleDeleteUnpublished(item.id)}
                          className="h-7 w-7 p-0 text-rose-500 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                          title="Удалить из архива"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )
        ) : filteredOrders.length === 0 ? (
          <EmptyState
            icon={Search}
            title="Заявки не найдены"
            description="Попробуйте сбросить поисковый запрос или фильтр по менеджеру"
            className="py-16"
          />
        ) : (
          filteredOrders.map((order) => {
            const link = clonedLinks.find(
              (l) => l.our_load_id === order.id || l.our_load_number === order.order_number
            );
            return (
              <OrderCard
                key={order.id}
                order={order}
                link={link}
                managers={managers}
                assignedManager={getAssignedManager(order)}
                isCollapsed={Boolean(collapsedOrders[order.id])}
                onToggleCollapse={toggleOrderCollapse}
                onQuickAssign={handleQuickAssign}
                onViewResponses={onViewResponses}
                onStealthClone={onStealthClone}
                onGenerateDoc={onGenerateDoc}
                onOpenEmailModal={handleOpenEmailModal}
                onSelectOrder={onSelectOrder}
                noteInfo={quickNotesMap[order.id]}
                onOpenEditNote={handleOpenEditNote}
                onAddQuickTag={handleAddQuickTag}
                onInlineNoteBlur={handleInlineNoteBlur}
                onNotify={onNotify}
                onAcceptDonor={handleAcceptDonor}
                onDismissDonor={handleDismissDonor}
                parseDonorNotice={parseDonorNotice}
              />
            );
          })
        )}
      </div>

      {/* Модалка редактирования заметки */}
      {editingNoteOrder && (
        <div className="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-xl w-full max-w-md overflow-hidden">
            <div className="px-5 py-3.5 border-b border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between">
              <h3 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF]">Заметка по рейсу {editingNoteOrder.order_number}</h3>
              <button onClick={() => setEditingNoteOrder(null)} className="p-1 text-[#88909E] hover:text-[#181A1F] dark:hover:text-white cursor-pointer">
                <X className="w-4 h-4" />
              </button>
            </div>
            <div className="p-5 space-y-4 text-xs">
              <div>
                <label className="block font-medium mb-1.5 text-[#181A1F] dark:text-[#EAECEF]">Текст заметки</label>
                <textarea
                  rows={4}
                  value={noteText}
                  onChange={(e) => setNoteText(e.target.value)}
                  className="w-full p-2.5 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg resize-none text-xs focus:outline-none focus:ring-1 focus:ring-amber-500 focus:border-amber-500"
                />
              </div>
              <div className="flex justify-end gap-2">
                <Button variant="outline" size="sm" onClick={() => setEditingNoteOrder(null)}>
                  Отмена
                </Button>
                <Button variant="primary" size="sm" disabled={isSavingNote} onClick={handleSaveNote}>
                  {isSavingNote ? 'Сохранение...' : 'Сохранить'}
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Модалка КП на Email */}
      {emailModalOrder && (
        <div className="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-xl w-full max-w-lg p-5 space-y-3 text-xs">
            <div className="flex justify-between items-center pb-2.5 border-b border-[#E5E7EB] dark:border-[#2E333D]">
              <h3 className="font-bold text-sm text-[#181A1F] dark:text-[#EAECEF]">Предложение перевозчику ({emailModalOrder.order_number})</h3>
              <button onClick={() => setEmailModalOrder(null)} className="p-1 text-[#88909E] hover:text-[#181A1F] dark:hover:text-white cursor-pointer">
                <X className="w-4 h-4" />
              </button>
            </div>
            <form onSubmit={handleSendEmail} className="space-y-3">
              <div>
                <label className="block font-medium mb-1 text-[#181A1F] dark:text-[#EAECEF]">Email перевозчика</label>
                <input
                  type="email"
                  required
                  value={emailForm.carrierEmail}
                  onChange={(e) => setEmailForm({ ...emailForm, carrierEmail: e.target.value })}
                  className="w-full px-3 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs focus:outline-none focus:ring-1 focus:ring-amber-500 focus:border-amber-500"
                />
              </div>
              <div>
                <label className="block font-medium mb-1 text-[#181A1F] dark:text-[#EAECEF]">Тема</label>
                <input
                  type="text"
                  required
                  value={emailForm.subject}
                  onChange={(e) => setEmailForm({ ...emailForm, subject: e.target.value })}
                  className="w-full px-3 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs focus:outline-none focus:ring-1 focus:ring-amber-500 focus:border-amber-500"
                />
              </div>
              <div>
                <label className="block font-medium mb-1 text-[#181A1F] dark:text-[#EAECEF]">Текст</label>
                <textarea
                  rows={4}
                  required
                  value={emailForm.body}
                  onChange={(e) => setEmailForm({ ...emailForm, body: e.target.value })}
                  className="w-full p-2.5 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs resize-none focus:outline-none focus:ring-1 focus:ring-amber-500 focus:border-amber-500"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2 border-t border-[#E5E7EB] dark:border-[#2E333D]">
                <Button type="button" variant="outline" size="sm" onClick={() => setEmailModalOrder(null)}>
                  Отмена
                </Button>
                <Button type="submit" variant="primary" size="sm" disabled={isSendingEmail}>
                  {isSendingEmail ? 'Отправка...' : 'Отправить'}
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Модалка результатов поиска конкурентов */}
      {competitorModal.open && (
        <div className="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-xl w-full max-w-md p-5 space-y-3 text-xs">
            <div className="flex justify-between items-center pb-2 border-b border-[#E5E7EB] dark:border-[#2E333D]">
              <h3 className="font-bold text-sm text-[#181A1F] dark:text-[#EAECEF]">Сканирование конкурентов</h3>
              <button onClick={() => setCompetitorModal({ open: false, message: '', competitors: [] })} className="p-1 text-[#88909E] hover:text-[#181A1F] dark:hover:text-white cursor-pointer">
                <X className="w-4 h-4" />
              </button>
            </div>
            <p className="text-[#64748B] dark:text-[#94A3B8]">{competitorModal.message}</p>
            <div className="p-3 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20 rounded-lg">
              Прямых дубликатов наших заявок от сторонних экспедиторов не обнаружено. Ваши ставки защищены.
            </div>
            <div className="flex justify-end pt-2 border-t border-[#E5E7EB] dark:border-[#2E333D]">
              <Button
                size="sm"
                variant="primary"
                onClick={() => setCompetitorModal({ open: false, message: '', competitors: [] })}
              >
                Понятно
              </Button>
            </div>
          </div>
        </div>
      )}

      {/* Модалка управления логистами / менеджерами */}
      {manageManagersOpen && (
        <div className="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-xl w-full max-w-lg p-5 space-y-4 text-xs">
            <div className="flex justify-between items-center pb-2.5 border-b border-[#E5E7EB] dark:border-[#2E333D]">
              <div>
                <h3 className="font-bold text-sm text-[#181A1F] dark:text-[#EAECEF]">Управление менеджерами и логистами</h3>
                <p className="text-[11px] text-[#64748B] dark:text-[#94A3B8] mt-0.5">
                  Персональные вкладки для диспетчерского терминала.
                </p>
              </div>
              <button onClick={() => setManageManagersOpen(false)} className="p-1 text-[#88909E] hover:text-[#181A1F] dark:hover:text-white cursor-pointer">
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="space-y-2 border border-[#E5E7EB] dark:border-[#2E333D] rounded-lg divide-y divide-[#E5E7EB] dark:divide-[#2E333D] max-h-56 overflow-auto">
              {managers.map((mgr) => (
                <div key={mgr.id} className="p-2.5 flex items-center justify-between bg-[#FAFBFB] dark:bg-[#16181D]">
                  <div className="flex items-center gap-2">
                    <span className="font-bold text-xs text-[#181A1F] dark:text-[#EAECEF] flex items-center gap-1.5">
                      <User className="w-3.5 h-3.5 text-[#64748B] dark:text-[#94A3B8]" />
                      <span>{mgr.name}</span>
                    </span>
                    <span className="text-[10px] bg-[#F4F5F6] dark:bg-[#20252E] px-2 py-0.5 rounded text-[#64748B] dark:text-[#94A3B8] font-mono">
                      Ключ: "{mgr.keyword}" {mgr.contactId ? `• ContactID ${mgr.contactId}` : ''}
                    </span>
                  </div>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => handleDeleteManager(mgr.id)}
                    disabled={managers.length <= 1}
                    className="h-6 text-[10px] text-rose-500 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                    title="Удалить менеджера"
                  >
                    <Trash2 className="w-3 h-3 mr-1" /> Удалить
                  </Button>
                </div>
              ))}
            </div>

            <form onSubmit={handleAddManager} className="p-3 bg-[#F4F5F6] dark:bg-[#16181B] rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] space-y-2">
              <span className="font-bold text-[11px] text-[#181A1F] dark:text-[#EAECEF] block">
                + Добавить нового логиста
              </span>
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                <input
                  placeholder="Имя (напр. Анна)"
                  value={newMgrName}
                  onChange={(e) => setNewMgrName(e.target.value)}
                  required
                  className="h-8 px-2.5 text-xs rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-amber-500"
                />
                <input
                  placeholder="Ключ поиска (анна)"
                  value={newMgrKeyword}
                  onChange={(e) => setNewMgrKeyword(e.target.value)}
                  className="h-8 px-2.5 text-xs rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-amber-500"
                />
                <input
                  placeholder="ATI ContactId (опц.)"
                  value={newMgrContactId}
                  onChange={(e) => setNewMgrContactId(e.target.value)}
                  className="h-8 px-2.5 text-xs rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-amber-500"
                />
              </div>
              <div className="flex justify-end pt-1">
                <Button type="submit" size="sm" variant="primary" className="h-7 text-xs">
                  Добавить
                </Button>
              </div>
            </form>

            <div className="flex justify-end pt-2 border-t border-[#E5E7EB] dark:border-[#2E333D]">
              <Button size="sm" variant="outline" onClick={() => setManageManagersOpen(false)}>
                Готово
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
