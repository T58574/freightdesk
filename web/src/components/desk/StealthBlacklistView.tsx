import React, { useState, useEffect, useCallback } from 'react';
import { api } from '../../lib/api';
import type { StealthFirm } from '../../types';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';
import { SearchInput } from '../ui/SearchInput';
import { EmptyState } from '../ui/EmptyState';
import {
  ShieldAlert,
  Plus,
  Trash2,
  ExternalLink,
  EyeOff,
  Building2,
  RefreshCw,
  X,
  Star,
} from 'lucide-react';

interface StealthBlacklistViewProps {
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const StealthBlacklistView: React.FC<StealthBlacklistViewProps> = ({ onNotify }) => {
  const [firms, setFirms] = useState<StealthFirm[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // Модалка добавления фирмы
  const [isAddModalOpen, setIsAddModalOpen] = useState<boolean>(false);
  const [addForm, setAddForm] = useState({
    firm_ati_id: '',
    firm_name: '',
    rating: 5.0,
    category: 'custom',
    notes: '',
  });
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);

  const loadStealthFirms = useCallback(async () => {
    setIsLoading(true);
    try {
      const res = await api.getDeskStealthFirms();
      if (res.success && res.firms) {
        setFirms(res.firms);
      }
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка загрузки Стелс-списка');
    } finally {
      setIsLoading(false);
    }
  }, [onNotify]);

  useEffect(() => {
    void loadStealthFirms();
  }, [loadStealthFirms]);

  const handleAddFirm = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!addForm.firm_ati_id.trim()) {
      onNotify?.('error', 'Укажите ATI ID фирмы');
      return;
    }
    if (!addForm.firm_name.trim()) {
      onNotify?.('error', 'Укажите наименование фирмы');
      return;
    }

    setIsSubmitting(true);
    try {
      await api.addDeskStealthFirm({
        firm_ati_id: addForm.firm_ati_id.trim(),
        firm_name: addForm.firm_name.trim(),
        rating: Number(addForm.rating) || 5.0,
        category: addForm.category,
        notes: addForm.notes.trim(),
      });
      onNotify?.('success', `Фирма #${addForm.firm_ati_id} успешно добавлена в Стелс-список`);
      setIsAddModalOpen(false);
      setAddForm({
        firm_ati_id: '',
        firm_name: '',
        rating: 5.0,
        category: 'custom',
        notes: '',
      });
      await loadStealthFirms();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка добавления в Стелс-список');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDeleteFirm = async (firmAtiId: string, firmName: string) => {
    if (!window.confirm(`Удалить фирму "${firmName}" (ATI ID: ${firmAtiId}) из Стелс-списка?`)) {
      return;
    }
    try {
      await api.deleteDeskStealthFirm(firmAtiId);
      onNotify?.('success', `Фирма #${firmAtiId} удалена из Стелс-списка`);
      await loadStealthFirms();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления фирмы');
    }
  };

  // Фильтрация
  const filteredFirms = firms.filter((f) => {
    const q = searchQuery.toLowerCase().trim();
    const matchSearch =
      !q ||
      f.firm_name.toLowerCase().includes(q) ||
      f.firm_ati_id.toLowerCase().includes(q) ||
      (f.notes && f.notes.toLowerCase().includes(q));

    if (selectedCategory === 'all') return matchSearch;
    return matchSearch && f.category === selectedCategory;
  });

  const countCompetitors = firms.filter((f) => f.category === 'competitor').length;
  const countBase = firms.filter((f) => f.category === 'base').length;
  const countCustom = firms.filter((f) => f.category === 'custom' || !f.category).length;

  return (
    <div className="flex flex-col h-full space-y-4">
      {/* Верхняя панель действий и статистики */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div className="flex items-center gap-2 flex-wrap">
          <Badge variant="danger">
            {firms.length} фирм в чёрном списке
          </Badge>
          <span className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
            Клонированные заявки автоматически скрываются от этих контрагентов при публикации
          </span>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <Button
            size="sm"
            variant="outline"
            onClick={() => void loadStealthFirms()}
            disabled={isLoading}
            className="h-8"
          >
            <RefreshCw className={`w-3.5 h-3.5 mr-1.5 ${isLoading ? 'animate-spin' : ''}`} />
            Обновить
          </Button>
          <Button
            size="sm"
            variant="primary"
            onClick={() => setIsAddModalOpen(true)}
            className="h-8 bg-rose-600 hover:bg-rose-700 text-white"
          >
            <Plus className="w-4 h-4 mr-1.5" />
            Добавить фирму
          </Button>
        </div>
      </div>

      {/* Метрики */}
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] p-3 rounded-lg border border-[#E5E7EB] dark:border-[#2E333D]">
          <div className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0] font-medium">Всего в Стелс-списке</div>
          <div className="text-xl font-bold font-mono text-[#181A1F] dark:text-[#EAECEF] mt-1">
            {firms.length}
          </div>
        </div>
        <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] p-3 rounded-lg border border-[#E5E7EB] dark:border-[#2E333D]">
          <div className="text-[11px] text-rose-600 dark:text-rose-400 font-medium">Прямые конкуренты</div>
          <div className="text-xl font-bold font-mono text-rose-600 dark:text-rose-400 mt-1">
            {countCompetitors}
          </div>
        </div>
        <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] p-3 rounded-lg border border-[#E5E7EB] dark:border-[#2E333D]">
          <div className="text-[11px] text-amber-600 dark:text-amber-400 font-medium">Базовый блэклист</div>
          <div className="text-xl font-bold font-mono text-amber-600 dark:text-amber-400 mt-1">
            {countBase}
          </div>
        </div>
        <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] p-3 rounded-lg border border-[#E5E7EB] dark:border-[#2E333D]">
          <div className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0] font-medium">Собственные исключения</div>
          <div className="text-xl font-bold font-mono text-[#181A1F] dark:text-[#EAECEF] mt-1">
            {countCustom}
          </div>
        </div>
      </div>

      {/* Панель фильтров и поиска */}
      <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] overflow-hidden flex flex-col flex-1 shadow-xs">
        <div className="px-4 py-2.5 border-b border-[#E5E7EB] dark:border-[#2E333D] flex flex-wrap items-center justify-between gap-3 bg-[#F4F5F6] dark:bg-[#16181B] text-xs">
          {/* Категории */}
          <div className="flex items-center gap-1.5">
            <span className="text-[#5A606D] dark:text-[#9DA4B0] font-medium mr-1">Категория:</span>
            {[
              { id: 'all', label: 'Все фирмы', count: firms.length },
              { id: 'competitor', label: 'Конкуренты', count: countCompetitors },
              { id: 'base', label: 'Базовые', count: countBase },
              { id: 'custom', label: 'Пользовательские', count: countCustom },
            ].map((tab) => (
              <button
                key={tab.id}
                onClick={() => setSelectedCategory(tab.id)}
                className={`px-2.5 py-1 rounded-md text-xs font-medium transition-colors cursor-pointer flex items-center gap-1.5 ${
                  selectedCategory === tab.id
                    ? 'bg-rose-600 text-white shadow-xs font-semibold'
                    : 'bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#5A606D] dark:text-[#9DA4B0] hover:bg-[#EAECEF] dark:hover:bg-[#242830] border border-[#E5E7EB] dark:border-[#2E333D]'
                }`}
              >
                <span>{tab.label}</span>
                <span className="text-[10px] font-mono px-1 rounded bg-black/10 dark:bg-white/10">
                  {tab.count}
                </span>
              </button>
            ))}
          </div>

          {/* Быстрый поиск */}
          <div className="w-64">
            <SearchInput
              placeholder="Поиск по ATI ID или названию..."
              value={searchQuery}
              onChangeValue={setSearchQuery}
            />
          </div>
        </div>

        {/* Таблица */}
        <div className="flex-1 overflow-auto">
          <table className="w-full text-left border-collapse text-xs">
            <thead className="bg-[#F4F5F6] dark:bg-[#16181B] sticky top-0 z-10 text-[11px] font-semibold text-[#5A606D] dark:text-[#9DA4B0] uppercase tracking-wider border-b border-[#E5E7EB] dark:border-[#2E333D]">
              <tr>
                <th className="py-2.5 px-3 w-32">ATI ID</th>
                <th className="py-2.5 px-3">Наименование контрагента</th>
                <th className="py-2.5 px-3 w-32">Категория</th>
                <th className="py-2.5 px-3 w-28">Рейтинг</th>
                <th className="py-2.5 px-3">Примечание</th>
                <th className="py-2.5 px-3 w-28 text-right">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#E5E7EB] dark:divide-[#2E333D]">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="text-center py-12 text-[#88909E] dark:text-[#636B78]">
                    Загрузка Стелс-списка...
                  </td>
                </tr>
              ) : filteredFirms.length === 0 ? (
                <tr>
                  <td colSpan={6} className="p-0">
                    <EmptyState
                      icon={EyeOff}
                      title="Фирмы не найдены"
                      description="Попробуйте изменить поисковый запрос или фильтр по категории"
                      className="py-12"
                    />
                  </td>
                </tr>
              ) : (
                filteredFirms.map((firm) => (
                  <tr
                    key={firm.firm_ati_id}
                    className="h-10 hover:bg-[#FEE2E2]/30 dark:hover:bg-[#450A0A]/20 transition-colors"
                  >
                    {/* ATI ID */}
                    <td className="py-1.5 px-3">
                      <a
                        href={`https://ati.su/firms/${firm.firm_ati_id}/info`}
                        target="_blank"
                        rel="noreferrer"
                        className="font-mono font-bold text-xs text-rose-600 dark:text-rose-400 hover:underline flex items-center gap-1"
                        title="Открыть карточку фирмы на ATI.SU"
                      >
                        <span>#{firm.firm_ati_id}</span>
                        <ExternalLink className="w-3 h-3 opacity-60" />
                      </a>
                    </td>

                    {/* Название */}
                    <td className="py-1.5 px-3">
                      <div className="font-semibold text-xs text-[#181A1F] dark:text-[#EAECEF] flex items-center gap-2">
                        <Building2 className="w-3.5 h-3.5 text-[#88909E] dark:text-[#636B78] shrink-0" />
                        <span className="truncate max-w-[260px]">{firm.firm_name}</span>
                      </div>
                    </td>

                    {/* Категория */}
                    <td className="py-1.5 px-3">
                      {firm.category === 'competitor' ? (
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-rose-500/10 text-rose-700 dark:text-rose-400 border border-rose-500/20">
                          Конкурент
                        </span>
                      ) : firm.category === 'base' ? (
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-[#E5E7EB] dark:bg-[#2E333D] text-[#5A606D] dark:text-[#9DA4B0] border border-[#CBD0D8] dark:border-[#3F4552]">
                          Базовый
                        </span>
                      ) : (
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20">
                          Свой
                        </span>
                      )}
                    </td>

                    {/* Рейтинг */}
                    <td className="py-1.5 px-3 font-mono text-xs">
                      <span className="inline-flex items-center">
                        <Star className="w-3 h-3 fill-amber-500 text-amber-500 mr-1" />
                        <span className="font-semibold">{firm.rating ? firm.rating.toFixed(1) : '5.0'}</span>
                      </span>
                    </td>

                    {/* Примечание */}
                    <td className="py-1.5 px-3 text-[#5A606D] dark:text-[#9DA4B0] text-xs">
                      <span className="truncate max-w-[280px] block" title={firm.notes}>
                        {firm.notes || '—'}
                      </span>
                    </td>

                    {/* Действие */}
                    <td className="py-1.5 px-3 text-right">
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => handleDeleteFirm(firm.firm_ati_id, firm.firm_name)}
                        className="h-7 px-2 text-rose-600 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                        title="Удалить из Стелс-списка"
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                      </Button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Модалка добавления контрагента в Стелс-список */}
      {isAddModalOpen && (
        <div className="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-xl w-full max-w-md overflow-hidden animate-in fade-in zoom-in-95 duration-150">
            <div className="px-5 py-4 border-b border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between bg-[#F4F5F6] dark:bg-[#16181B]">
              <div className="flex items-center gap-2">
                <ShieldAlert className="w-5 h-5 text-rose-600 dark:text-rose-400" />
                <h3 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF]">
                  Добавить фирму в Стелс-список
                </h3>
              </div>
              <button
                onClick={() => setIsAddModalOpen(false)}
                className="text-[#88909E] hover:text-[#181A1F] dark:hover:text-[#EAECEF] p-1 rounded cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <form onSubmit={handleAddFirm} className="p-5 space-y-4 text-xs">
              <div>
                <label className="block font-medium text-[#181A1F] dark:text-[#EAECEF] mb-1">
                  ATI ID фирмы <span className="text-rose-600">*</span>
                </label>
                <input
                  type="text"
                  required
                  placeholder="Например: 123456"
                  value={addForm.firm_ati_id}
                  onChange={(e) => setAddForm({ ...addForm, firm_ati_id: e.target.value })}
                  className="w-full px-3 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg font-mono text-xs focus:ring-1 focus:ring-rose-500 focus:outline-none"
                />
              </div>

              <div>
                <label className="block font-medium text-[#181A1F] dark:text-[#EAECEF] mb-1">
                  Наименование организации <span className="text-rose-600">*</span>
                </label>
                <input
                  type="text"
                  required
                  placeholder="ООО ТрансЛогистик"
                  value={addForm.firm_name}
                  onChange={(e) => setAddForm({ ...addForm, firm_name: e.target.value })}
                  className="w-full px-3 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs focus:ring-1 focus:ring-rose-500 focus:outline-none"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block font-medium text-[#181A1F] dark:text-[#EAECEF] mb-1">
                    Категория
                  </label>
                  <select
                    value={addForm.category}
                    onChange={(e) => setAddForm({ ...addForm, category: e.target.value })}
                    className="w-full px-2.5 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs focus:ring-1 focus:ring-rose-500 focus:outline-none"
                  >
                    <option value="competitor">Конкурент</option>
                    <option value="custom">Пользовательский</option>
                    <option value="base">Базовый</option>
                  </select>
                </div>

                <div>
                  <label className="block font-medium text-[#181A1F] dark:text-[#EAECEF] mb-1">
                    Рейтинг ATI (звезд)
                  </label>
                  <input
                    type="number"
                    step="0.1"
                    min="0"
                    max="5"
                    value={addForm.rating}
                    onChange={(e) => setAddForm({ ...addForm, rating: parseFloat(e.target.value) || 5.0 })}
                    className="w-full px-3 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs font-mono focus:ring-1 focus:ring-rose-500 focus:outline-none"
                  />
                </div>
              </div>

              <div>
                <label className="block font-medium text-[#181A1F] dark:text-[#EAECEF] mb-1">
                  Примечание / Причина добавления
                </label>
                <textarea
                  rows={2}
                  placeholder="Например: Прямой экспедитор на маршруте Москва - Казань, перехватывает ставки"
                  value={addForm.notes}
                  onChange={(e) => setAddForm({ ...addForm, notes: e.target.value })}
                  className="w-full px-3 py-2 bg-[#FAFBFB] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs focus:ring-1 focus:ring-rose-500 focus:outline-none resize-none"
                />
              </div>

              <div className="pt-3 border-t border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-end gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setIsAddModalOpen(false)}
                >
                  Отмена
                </Button>
                <Button
                  type="submit"
                  variant="primary"
                  size="sm"
                  disabled={isSubmitting}
                  className="bg-rose-600 hover:bg-rose-700 text-white"
                >
                  {isSubmitting ? 'Сохранение...' : 'Заблокировать'}
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};
