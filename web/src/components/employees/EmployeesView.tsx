import React, { useState, useEffect, useMemo, useCallback } from 'react';
import { api } from '../../lib/api';
import type { Employee, ATIOrder } from '../../types';
import { Card } from '../ui/Card';
import { Button } from '../ui/Button';
import { Badge } from '../ui/Badge';
import { SearchInput } from '../ui/SearchInput';
import { Modal } from '../ui/Modal';
import { EmptyState } from '../ui/EmptyState';
import {
  Phone,
  Mail,
  Send,
  Plus,
  Edit2,
  Trash2,
  ArrowRightLeft,
  Briefcase,
  AlertCircle,
  Truck,
  CheckCircle2,
  X,
} from 'lucide-react';

export interface EmployeesViewProps {
  orders: ATIOrder[];
  onAssignManager?: (managerId: string, loadId: string) => Promise<void>;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

const DEFAULT_COLORS = [
  '#D97706', // amber
  '#2563EB', // blue
  '#059669', // emerald
  '#7C3AED', // purple
  '#DC2626', // red
  '#0891B2', // cyan
  '#EA580C', // orange
  '#4B5563', // gray
];

export const EmployeesView: React.FC<EmployeesViewProps> = ({
  orders,
  onAssignManager: _onAssignManager,
  onNotify,
}) => {
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);

  // Модалка добавления / редактирования сотрудника
  const [isEditModalOpen, setIsEditModalOpen] = useState<boolean>(false);
  const [editingEmployee, setEditingEmployee] = useState<Employee | null>(null);
  const [formName, setFormName] = useState('');
  const [formRole, setFormRole] = useState('Логист-экспедитор');
  const [formPhone, setFormPhone] = useState('');
  const [formEmail, setFormEmail] = useState('');
  const [formTelegram, setFormTelegram] = useState('');
  const [formKeyword, setFormKeyword] = useState('');
  const [formContactId, setFormContactId] = useState('');
  const [formStatus, setFormStatus] = useState<'active' | 'vacation' | 'duty' | 'inactive'>('active');
  const [formColor, setFormColor] = useState(DEFAULT_COLORS[0]);
  const [isSubmitting, setIsSubmitting] = useState(false);

  // Модалка передачи всех заявок (Смена дежурства / Уход в отпуск)
  const [isTransferModalOpen, setIsTransferModalOpen] = useState<boolean>(false);
  const [transferFromId, setTransferFromId] = useState<string>('');
  const [transferToId, setTransferToId] = useState<string>('');
  const [isTransferring, setIsTransferring] = useState<boolean>(false);

  // Модалка назначения свободного груза
  const [isAssignModalOpen, setIsAssignModalOpen] = useState<boolean>(false);
  const [assigningToEmployee, setAssigningToEmployee] = useState<Employee | null>(null);
  const [assignSearch, setAssignSearch] = useState<string>('');

  // Загрузка сотрудников из SQLite БД
  const loadEmployees = useCallback(async () => {
    setIsLoading(true);
    try {
      const res = await api.getDeskManagers();
      if (res.success && Array.isArray(res.managers)) {
        setEmployees(res.managers);
      }
    } catch (err: any) {
      console.error('Ошибка загрузки сотрудников:', err);
      onNotify?.('error', 'Не удалось загрузить список сотрудников');
    } finally {
      setIsLoading(false);
    }
  }, [onNotify]);

  useEffect(() => {
    void loadEmployees();
  }, [loadEmployees]);

  // Сохранение списка сотрудников на бэкенд в SQLite app_settings
  const saveEmployeesToDb = async (updated: Employee[]) => {
    setEmployees(updated);
    try {
      await api.saveDeskManagers(updated);
      onNotify?.('success', 'Изменения сотрудников сохранены в базе данных');
    } catch (err: any) {
      console.error('Ошибка сохранения сотрудников:', err);
      onNotify?.('error', 'Ошибка сохранения: ' + (err.message || ''));
      await loadEmployees();
    }
  };

  // Открытие формы добавления нового сотрудника
  const handleOpenAddModal = () => {
    setEditingEmployee(null);
    setFormName('');
    setFormRole('Логист-экспедитор');
    setFormPhone('');
    setFormEmail('');
    setFormTelegram('');
    setFormKeyword('');
    setFormContactId('');
    setFormStatus('active');
    setFormColor(DEFAULT_COLORS[employees.length % DEFAULT_COLORS.length]);
    setIsEditModalOpen(true);
  };

  // Открытие формы редактирования
  const handleOpenEditModal = (emp: Employee) => {
    setEditingEmployee(emp);
    setFormName(emp.name);
    setFormRole(emp.role || 'Логист-экспедитор');
    setFormPhone(emp.phone || '');
    setFormEmail(emp.email || '');
    setFormTelegram(emp.telegram || '');
    setFormKeyword(emp.keyword || '');
    setFormContactId(emp.contactId || '');
    setFormStatus(emp.status || 'active');
    setFormColor(emp.color || DEFAULT_COLORS[0]);
    setIsEditModalOpen(true);
  };

  // Сабмит формы добавления/редактирования
  const handleSaveEmployee = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formName.trim()) {
      onNotify?.('error', 'Укажите ФИО сотрудника');
      return;
    }

    setIsSubmitting(true);
    try {
      if (editingEmployee) {
        // Редактирование
        const updated = employees.map((emp) =>
          emp.id === editingEmployee.id
            ? {
                ...emp,
                name: formName.trim(),
                role: formRole.trim(),
                phone: formPhone.trim(),
                email: formEmail.trim(),
                telegram: formTelegram.trim().replace(/^@/, ''),
                keyword: formKeyword.trim() || formName.trim().toLowerCase(),
                contactId: formContactId.trim(),
                status: formStatus,
                color: formColor,
              }
            : emp
        );
        await saveEmployeesToDb(updated);
        onNotify?.('success', `Данные сотрудника ${formName} обновлены`);
      } else {
        // Добавление
        const newEmp: Employee = {
          id: `emp_${Date.now()}`,
          name: formName.trim(),
          role: formRole.trim(),
          phone: formPhone.trim(),
          email: formEmail.trim(),
          telegram: formTelegram.trim().replace(/^@/, ''),
          keyword: formKeyword.trim() || formName.trim().toLowerCase(),
          contactId: formContactId.trim(),
          status: formStatus,
          color: formColor,
          assigned_load_ids: [],
        };
        const updated = [...employees, newEmp];
        await saveEmployeesToDb(updated);
        onNotify?.('success', `Сотрудник ${formName} добавлен в штат`);
      }
      setIsEditModalOpen(false);
    } finally {
      setIsSubmitting(false);
    }
  };

  // Удаление сотрудника
  const handleDeleteEmployee = async (id: string, name: string) => {
    if (employees.length <= 1) {
      onNotify?.('error', 'В системе должен оставаться как минимум один ответственный сотрудник');
      return;
    }
    if (!confirm(`Вы действительно хотите удалить сотрудника "${name}"? Все закрепленные за ним заявки перейдут первому активному сотруднику.`)) {
      return;
    }

    const remaining = employees.filter((e) => e.id !== id);
    // Переносим назначенные заявки первому в списке
    const deleted = employees.find((e) => e.id === id);
    if (deleted?.assigned_load_ids && deleted.assigned_load_ids.length > 0 && remaining.length > 0) {
      remaining[0].assigned_load_ids = [
        ...(remaining[0].assigned_load_ids || []),
        ...deleted.assigned_load_ids,
      ];
    }

    await saveEmployeesToDb(remaining);
    onNotify?.('info', `Сотрудник ${name} удален`);
  };

  // Назначение заявки на сотрудника
  const handleAssignLoad = async (employeeId: string, loadId: string) => {
    try {
      const res = await api.assignLoadToManager(employeeId, loadId);
      if (res.success && Array.isArray(res.managers)) {
        setEmployees(res.managers);
        onNotify?.('success', res.message || 'Груз успешно закреплен за сотрудником');
      } else {
        await loadEmployees();
      }
    } catch (err: any) {
      onNotify?.('error', 'Ошибка назначения: ' + (err.message || ''));
    }
  };

  // Открепление заявки от сотрудника
  const handleUnassignLoad = async (employeeId: string, loadId: string) => {
    const updated = employees.map((emp) => {
      if (emp.id === employeeId) {
        return {
          ...emp,
          assigned_load_ids: (emp.assigned_load_ids || []).filter(
            (id) => id !== loadId && !loadId.includes(id)
          ),
        };
      }
      return emp;
    });
    await saveEmployeesToDb(updated);
    onNotify?.('info', 'Груз откреплен от сотрудника');
  };

  // Массовая передача всех заявок
  const handleTransferAll = async () => {
    if (!transferFromId || !transferToId) {
      onNotify?.('error', 'Выберите обоих сотрудников для передачи');
      return;
    }
    if (transferFromId === transferToId) {
      onNotify?.('error', 'Нельзя передать заявки самому себе');
      return;
    }

    setIsTransferring(true);
    try {
      const res = await api.reassignAllLoads(transferFromId, transferToId);
      if (res.success) {
        if (Array.isArray(res.managers)) {
          setEmployees(res.managers);
        } else {
          await loadEmployees();
        }
        onNotify?.('success', res.message || `Передано заявок: ${res.transferred}`);
        setIsTransferModalOpen(false);
      }
    } catch (err: any) {
      onNotify?.('error', 'Ошибка передачи: ' + (err.message || ''));
    } finally {
      setIsTransferring(false);
    }
  };

  // Сопоставление заказов с сотрудниками
  const employeeLoadsMap = useMemo(() => {
    const map: Record<string, ATIOrder[]> = {};
    for (const emp of employees) {
      map[emp.id] = [];
    }

    for (const order of orders) {
      let matched = false;
      const shipper = (order.shipper_info || '').toLowerCase();

      // 1. Приоритет: прямое закрепление по ID
      for (const emp of employees) {
        const assigned = emp.assigned_load_ids || [];
        if (
          assigned.includes(order.id) ||
          assigned.includes(order.ati_order_id) ||
          assigned.includes(order.order_number)
        ) {
          map[emp.id].push(order);
          matched = true;
          break;
        }
      }

      // 2. Вторичное сопоставление по ключевому слову или contactId
      if (!matched) {
        for (const emp of employees) {
          const kw = emp.keyword?.toLowerCase().trim();
          const cid = emp.contactId?.trim();
          if (
            (kw && shipper.includes(kw)) ||
            (cid && (shipper.includes(`id:${cid}`) || shipper.includes(`#${cid}`)))
          ) {
            map[emp.id].push(order);
            matched = true;
            break;
          }
        }
      }
    }
    return map;
  }, [employees, orders]);


  // Список сотрудников
  const filteredEmployees = employees;

  // Подсчет статистики KPI
  const stats = useMemo(() => {
    const total = employees.length;
    const dutyCount = employees.filter((e) => e.status === 'duty').length;
    const activeCount = employees.filter((e) => e.status === 'active' || e.status === 'duty').length;
    const vacationCount = employees.filter((e) => e.status === 'vacation').length;
    let totalAssigned = 0;
    for (const loads of Object.values(employeeLoadsMap)) {
      totalAssigned += loads.length;
    }
    return { total, activeCount, dutyCount, vacationCount, totalAssigned };
  }, [employees, employeeLoadsMap]);

  const getStatusBadge = (status?: string) => {
    switch (status) {
      case 'duty':
        return <Badge variant="warning">На дежурстве</Badge>;
      case 'vacation':
        return <Badge variant="info">В отпуске</Badge>;
      case 'inactive':
        return <Badge variant="neutral">Неактивен</Badge>;
      case 'active':
      default:
        return <Badge variant="success">Активен</Badge>;
    }
  };

  return (
    <div className="h-full flex flex-col gap-4 overflow-hidden">
      {/* Минималистичная сводка по отделу и действия */}
      <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] rounded-lg shrink-0 text-xs">
        <div className="flex items-center gap-4 text-[#5A606D] dark:text-[#9DA4B0]">
          <span>
            Всего сотрудников: <strong className="text-[#181A1F] dark:text-[#EAECEF] font-mono font-bold">{employees.length}</strong>
          </span>
          <span>•</span>
          <span>
            На дежурстве: <strong className="text-amber-600 dark:text-amber-400 font-mono font-bold">{stats.dutyCount}</strong>
          </span>
          <span>•</span>
          <span>
            В работе заявок: <strong className="text-emerald-600 dark:text-emerald-400 font-mono font-bold">{stats.totalAssigned}</strong>
          </span>
        </div>

        <div className="flex items-center gap-2">
          {employees.length >= 2 && (
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                setTransferFromId(employees[0]?.id || '');
                setTransferToId(employees[1]?.id || '');
                setIsTransferModalOpen(true);
              }}
              className="text-xs h-7 border-[#E2E4E8] dark:border-[#2E333D]"
            >
              <ArrowRightLeft className="w-3.5 h-3.5 mr-1 text-[#5A606D] dark:text-[#9DA4B0]" />
              Передать все заявки
            </Button>
          )}

          <Button
            size="sm"
            variant="primary"
            onClick={handleOpenAddModal}
            className="text-xs font-semibold h-7"
          >
            <Plus className="w-3.5 h-3.5 mr-1" />
            Добавить сотрудника
          </Button>
        </div>
      </div>

      {/* Список / Сетка карточек сотрудников */}
      <div className="flex-1 overflow-y-auto space-y-3 custom-scrollbar pr-1">
        {isLoading ? (
          <div className="flex items-center justify-center p-12 text-sm text-[#5A606D] dark:text-[#9DA4B0]">
            Загрузка списка сотрудников...
          </div>
        ) : filteredEmployees.length === 0 ? (
          <EmptyState
            title="Сотрудники не найдены"
            description="В системе пока нет сотрудников. Добавьте первого логиста для распределения заявок."
            actionLabel="Добавить сотрудника"
            onAction={handleOpenAddModal}
          />
        ) : (
          filteredEmployees.map((emp) => {
            const assignedLoads = employeeLoadsMap[emp.id] || [];

            // Инициалы для аватара
            const initials = emp.name
              .split(' ')
              .map((w) => w.charAt(0))
              .join('')
              .toUpperCase()
              .slice(0, 2);

            return (
              <Card
                key={emp.id}
                className="p-4 transition-all hover:border-[#D97706]/40 dark:hover:border-[#F59E0B]/30"
              >
                <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 pb-3 border-b border-[#E2E4E8] dark:border-[#2E333D]">
                  {/* Левая часть: Аватар, имя, должность, контакты */}
                  <div className="flex items-start gap-3.5">
                    <div
                      className="w-11 h-11 rounded-full text-white font-bold text-sm flex items-center justify-center shrink-0 shadow-xs"
                      style={{ backgroundColor: emp.color || '#D97706' }}
                    >
                      {initials}
                    </div>

                    <div className="space-y-1">
                      <div className="flex items-center gap-2 flex-wrap">
                        <h3 className="font-bold text-sm text-[#181A1F] dark:text-[#EAECEF]">
                          {emp.name}
                        </h3>
                        {getStatusBadge(emp.status)}
                        <span className="text-xs text-[#5A606D] dark:text-[#9DA4B0] flex items-center gap-1">
                          <Briefcase className="w-3 h-3" />
                          {emp.role || 'Логист'}
                        </span>
                      </div>

                      {/* Контактная строка */}
                      <div className="flex items-center gap-3 text-xs text-[#5A606D] dark:text-[#9DA4B0] flex-wrap">
                        {emp.phone && (
                          <a
                            href={`tel:${emp.phone}`}
                            className="flex items-center gap-1 hover:text-[#D97706] dark:hover:text-[#F59E0B] transition-colors"
                          >
                            <Phone className="w-3 h-3" />
                            {emp.phone}
                          </a>
                        )}
                        {emp.telegram && (
                          <a
                            href={`https://t.me/${emp.telegram}`}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="flex items-center gap-1 text-sky-600 dark:text-sky-400 hover:underline"
                          >
                            <Send className="w-3 h-3" />
                            @{emp.telegram}
                          </a>
                        )}
                        {emp.email && (
                          <a
                            href={`mailto:${emp.email}`}
                            className="flex items-center gap-1 hover:text-[#D97706] dark:hover:text-[#F59E0B] transition-colors"
                          >
                            <Mail className="w-3 h-3" />
                            {emp.email}
                          </a>
                        )}
                        {emp.contactId && (
                          <span className="font-mono text-[11px] bg-[#EAECEF] dark:bg-[#242830] px-1.5 py-0.5 rounded">
                            ATI ID: #{emp.contactId}
                          </span>
                        )}
                        {emp.keyword && (
                          <span className="text-[11px] font-mono text-amber-700 dark:text-amber-400 bg-amber-500/10 px-1.5 py-0.5 rounded">
                            #{emp.keyword}
                          </span>
                        )}
                      </div>
                    </div>
                  </div>

                  {/* Правая часть: Заявки в работе + Кнопки управления */}
                  <div className="flex items-center justify-between lg:justify-end gap-4 shrink-0">
                    <div className="text-right">
                      <span className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0] block">В работе:</span>
                      <span className="font-mono font-bold text-sm text-[#181A1F] dark:text-[#EAECEF]">
                        {assignedLoads.length} {assignedLoads.length === 1 ? 'заявка' : assignedLoads.length >= 2 && assignedLoads.length <= 4 ? 'заявки' : 'заявок'}
                      </span>
                    </div>

                    {/* Кнопка быстрого добавления груза */}
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => {
                        setAssigningToEmployee(emp);
                        setAssignSearch('');
                        setIsAssignModalOpen(true);
                      }}
                      className="text-xs"
                      title="Закрепить груз за данным логистом"
                    >
                      <Plus className="w-3 h-3" />
                      Закрепить груз
                    </Button>

                    {/* Действия: Редактировать / Удалить */}
                    <div className="flex items-center gap-1">
                      <button
                        onClick={() => handleOpenEditModal(emp)}
                        className="p-1.5 rounded text-[#5A606D] hover:text-[#181A1F] dark:text-[#9DA4B0] dark:hover:text-[#EAECEF] hover:bg-[#EAECEF] dark:hover:bg-[#242830] transition-colors cursor-pointer"
                        title="Редактировать сотрудника"
                      >
                        <Edit2 className="w-3.5 h-3.5" />
                      </button>
                      <button
                        onClick={() => handleDeleteEmployee(emp.id, emp.name)}
                        className="p-1.5 rounded text-[#5A606D] hover:text-rose-600 dark:text-[#9DA4B0] dark:hover:text-rose-400 hover:bg-[#EAECEF] dark:hover:bg-[#242830] transition-colors cursor-pointer"
                        title="Удалить сотрудника"
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                </div>

                {/* Нижняя часть карточки: Закрепленные за ним грузы */}
                <div className="pt-3">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] uppercase tracking-wider flex items-center gap-1.5">
                      <Truck className="w-3.5 h-3.5 text-[#D97706]" />
                      Назначенные рейсы ({assignedLoads.length})
                    </span>
                    {assignedLoads.length > 0 && (
                      <span className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0]">
                        Суммарный объем: {assignedLoads.length} активных заявок
                      </span>
                    )}
                  </div>

                  {assignedLoads.length === 0 ? (
                    <div className="p-3 rounded bg-[#F4F5F6]/60 dark:bg-[#16181B]/60 border border-dashed border-[#E2E4E8] dark:border-[#2E333D] text-center text-xs text-[#88909E] dark:text-[#636B78]">
                      За сотрудником пока не закреплено ни одного груза. Нажмите «Закрепить груз» для распределения.
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-2">
                      {assignedLoads.map((load) => (
                        <div
                          key={load.id}
                          className="p-2.5 rounded bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E2E4E8] dark:border-[#2E333D] flex items-center justify-between gap-2 hover:border-[#D97706]/50 transition-colors"
                        >
                          <div className="min-w-0 flex-1">
                            <div className="flex items-center gap-1.5">
                              <span className="font-mono text-xs font-bold text-[#181A1F] dark:text-[#EAECEF] truncate">
                                {load.order_number || 'Рейс'}
                              </span>
                              {load.donor_load_id && (
                                <span className="text-[9px] px-1 py-0.2 rounded bg-amber-500/10 text-[#D97706] font-mono">
                                  Клон
                                </span>
                              )}
                            </div>
                            <p className="text-xs text-[#5A606D] dark:text-[#9DA4B0] truncate mt-0.5">
                              {load.route_from} ➔ {load.route_to}
                            </p>
                            <p className="text-[11px] font-mono font-medium text-emerald-600 dark:text-emerald-400 mt-0.5">
                              {(load.rate_nds || load.rate_nonds || 0).toLocaleString('ru-RU')} ₽
                              {load.margin_rub ? ` (+${load.margin_rub.toLocaleString('ru-RU')} ₽)` : ''}
                            </p>
                          </div>

                          {/* Кнопка открепления */}
                          <button
                            onClick={() => handleUnassignLoad(emp.id, load.id)}
                            className="p-1 rounded text-[#88909E] hover:text-rose-600 dark:hover:text-rose-400 hover:bg-[#EAECEF] dark:hover:bg-[#242830] transition-colors cursor-pointer shrink-0"
                            title="Открепить данный рейс от логиста"
                          >
                            <X className="w-3.5 h-3.5" />
                          </button>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </Card>
            );
          })
        )}
      </div>

      {/* МОДАЛКА: Добавить / Редактировать сотрудника */}
      <Modal
        isOpen={isEditModalOpen}
        onClose={() => setIsEditModalOpen(false)}
        title={editingEmployee ? 'Редактировать сотрудника' : 'Добавить нового сотрудника'}
        subtitle="Настройка роли, контактных данных, лимита заявок и фильтрации грузов"
        maxWidth="lg"
      >
        <form onSubmit={handleSaveEmployee} className="p-5 space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                ФИО сотрудника <span className="text-rose-500">*</span>
              </label>
              <input
                type="text"
                value={formName}
                onChange={(e) => setFormName(e.target.value)}
                placeholder="Смирнов Сергей Владимирович"
                required
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Должность / Роль
              </label>
              <input
                type="text"
                value={formRole}
                onChange={(e) => setFormRole(e.target.value)}
                placeholder="Старший логист-экспедитор"
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Рабочий телефон
              </label>
              <input
                type="text"
                value={formPhone}
                onChange={(e) => setFormPhone(e.target.value)}
                placeholder="+7 (999) 000-00-00"
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Рабочий Email
              </label>
              <input
                type="email"
                value={formEmail}
                onChange={(e) => setFormEmail(e.target.value)}
                placeholder="smirnov@company.ru"
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Telegram (логин без @)
              </label>
              <input
                type="text"
                value={formTelegram}
                onChange={(e) => setFormTelegram(e.target.value)}
                placeholder="logist_sergey"
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Статус сотрудника
              </label>
              <select
                value={formStatus}
                onChange={(e) => setFormStatus(e.target.value as any)}
                className="w-full h-8 px-2.5 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              >
                <option value="active">Активен (в штате)</option>
                <option value="duty">На дежурстве (дежурный диспетчер)</option>
                <option value="vacation">В отпуске (не принимать новые звонки)</option>
                <option value="inactive">Неактивен</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Ключевое слово для автофильтрации
              </label>
              <input
                type="text"
                value={formKeyword}
                onChange={(e) => setFormKeyword(e.target.value)}
                placeholder="сергей (поиск в примечаниях грузов)"
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                ID контакта в ATI.SU
              </label>
              <input
                type="text"
                value={formContactId}
                onChange={(e) => setFormContactId(e.target.value)}
                placeholder="0 или 1 (ID контактного лица ATI)"
                className="w-full h-8 px-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
              />
            </div>


            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Цвет бейджа / аватара
              </label>
              <div className="flex items-center gap-2 pt-1">
                {DEFAULT_COLORS.map((c) => (
                  <button
                    key={c}
                    type="button"
                    onClick={() => setFormColor(c)}
                    className={`w-6 h-6 rounded-full transition-transform cursor-pointer ${
                      formColor === c ? 'ring-2 ring-offset-2 ring-[#D97706] scale-110' : 'opacity-80 hover:opacity-100'
                    }`}
                    style={{ backgroundColor: c }}
                  />
                ))}
              </div>
            </div>
          </div>

          <div className="pt-3 border-t border-[#E2E4E8] dark:border-[#2E333D] flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setIsEditModalOpen(false)}
            >
              Отмена
            </Button>
            <Button
              type="submit"
              variant="primary"
              size="sm"
              disabled={isSubmitting}
            >
              {isSubmitting ? 'Сохранение...' : editingEmployee ? 'Обновить данные' : 'Создать сотрудника'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* МОДАЛКА: Передать все заявки от одного к другому */}
      <Modal
        isOpen={isTransferModalOpen}
        onClose={() => setIsTransferModalOpen(false)}
        title="Передать все заявки (Передача смены / Отпуск)"
        subtitle="Все назначенные грузы будут перенесены на принимающего сотрудника"
        maxWidth="md"
      >
        <div className="p-5 space-y-4">
          <div>
            <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
              Передать от кого (уходящий сотрудник):
            </label>
            <select
              value={transferFromId}
              onChange={(e) => setTransferFromId(e.target.value)}
              className="w-full h-8 px-2.5 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
            >
              {employees.map((emp) => (
                <option key={emp.id} value={emp.id}>
                  {emp.name} ({employeeLoadsMap[emp.id]?.length || 0} заявок)
                </option>
              ))}
            </select>
          </div>

          <div className="flex justify-center">
            <ArrowRightLeft className="w-5 h-5 text-[#D97706]" />
          </div>

          <div>
            <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
              Принимающий сотрудник (дежурный):
            </label>
            <select
              value={transferToId}
              onChange={(e) => setTransferToId(e.target.value)}
              className="w-full h-8 px-2.5 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-white dark:bg-[#16181B] text-xs text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706]"
            >
              {employees
                .filter((e) => e.id !== transferFromId)
                .map((emp) => (
                  <option key={emp.id} value={emp.id}>
                    {emp.name} ({employeeLoadsMap[emp.id]?.length || 0} заявок)
                  </option>
                ))}
            </select>
          </div>

          <div className="p-3 rounded bg-amber-50 dark:bg-amber-950/20 border border-amber-200 dark:border-amber-800/60 text-xs text-amber-800 dark:text-amber-300 flex items-start gap-2">
            <AlertCircle className="w-4 h-4 shrink-0 mt-0.5" />
            <div>
              Все активные рейсы и экспедиторские связки будут мгновенно перепривязаны в базе данных SQLite.
            </div>
          </div>

          <div className="pt-3 border-t border-[#E2E4E8] dark:border-[#2E333D] flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setIsTransferModalOpen(false)}
            >
              Отмена
            </Button>
            <Button
              type="button"
              variant="primary"
              size="sm"
              disabled={isTransferring || transferFromId === transferToId}
              onClick={handleTransferAll}
            >
              {isTransferring ? 'Передача...' : 'Подтвердить передачу'}
            </Button>
          </div>
        </div>
      </Modal>

      {/* МОДАЛКА: Назначить свободный груз на сотрудника */}
      <Modal
        isOpen={isAssignModalOpen}
        onClose={() => setIsAssignModalOpen(false)}
        title={`Закрепить груз за сотрудником: ${assigningToEmployee?.name || ''}`}
        subtitle="Выберите рейс для назначения в личную очередь логиста"
        maxWidth="lg"
      >
        <div className="p-5 space-y-3">
          <SearchInput
            value={assignSearch}
            onChangeValue={setAssignSearch}
            placeholder="Поиск рейса по номеру, маршруту, ставке..."
            sizeVariant="sm"
          />

          <div className="max-h-72 overflow-y-auto space-y-2 pr-1 custom-scrollbar">
            {orders
              .filter((o) => {
                const q = assignSearch.toLowerCase().trim();
                if (!q) return true;
                return (
                  o.order_number.toLowerCase().includes(q) ||
                  o.route_from.toLowerCase().includes(q) ||
                  o.route_to.toLowerCase().includes(q) ||
                  (o.cargo_info && o.cargo_info.toLowerCase().includes(q))
                );
              })
              .map((order) => {
                const isAlreadyAssigned = assigningToEmployee?.assigned_load_ids?.includes(order.id);

                return (
                  <div
                    key={order.id}
                    className="p-3 rounded border border-[#E2E4E8] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#16181B] flex items-center justify-between gap-3 hover:border-[#D97706]/40 transition-colors"
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <span className="font-mono text-xs font-bold text-[#181A1F] dark:text-[#EAECEF]">
                          {order.order_number}
                        </span>
                        <span className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
                          {order.route_from} ➔ {order.route_to}
                        </span>
                      </div>
                      <div className="flex items-center gap-3 text-[11px] text-[#5A606D] dark:text-[#9DA4B0] mt-1">
                        <span>Груз: {order.cargo_info || 'Общий'}</span>
                        <span className="font-mono font-medium text-emerald-600 dark:text-emerald-400">
                          {(order.rate_nds || order.rate_nonds || 0).toLocaleString('ru-RU')} ₽
                        </span>
                      </div>
                    </div>

                    <Button
                      size="sm"
                      variant={isAlreadyAssigned ? 'outline' : 'primary'}
                      disabled={isAlreadyAssigned}
                      onClick={async () => {
                        if (assigningToEmployee) {
                          await handleAssignLoad(assigningToEmployee.id, order.id);
                          setIsAssignModalOpen(false);
                        }
                      }}
                      className="text-xs shrink-0"
                    >
                      {isAlreadyAssigned ? (
                        <>
                          <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500" />
                          Закреплен
                        </>
                      ) : (
                        'Закрепить'
                      )}
                    </Button>
                  </div>
                );
              })}
          </div>

          <div className="pt-3 border-t border-[#E2E4E8] dark:border-[#2E333D] flex justify-end">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setIsAssignModalOpen(false)}
            >
              Закрыть
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  );
};
