import React, { useState, useEffect } from 'react';
import type { Vehicle } from '../../types';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import { Badge } from '../ui/Badge';
import { Modal } from '../ui/Modal';
import { SegmentedControl } from '../ui/SegmentedControl';
import { Copy, Check, Pencil } from 'lucide-react';
import { api } from '../../lib/api';

export interface VehicleModalProps {
  isOpen: boolean;
  onClose: () => void;
  vehicle?: Vehicle | null; // null => создание нового ТС
  initialEditMode?: boolean;
  onSaved: () => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const VehicleModal: React.FC<VehicleModalProps> = ({
  isOpen,
  onClose,
  vehicle,
  initialEditMode = false,
  onSaved,
  onNotify,
}) => {
  const isCreate = !vehicle;
  const [isEditMode, setIsEditMode] = useState<boolean>(isCreate || initialEditMode);
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const [vehicleType, setVehicleType] = useState<string>('tractor');
  const [makeModel, setMakeModel] = useState<string>('');
  const [plateNumber, setPlateNumber] = useState<string>('');
  const [stsNumber, setStsNumber] = useState<string>('');
  const [capacityTon, setCapacityTon] = useState<string>('20.0');
  const [volumeM3, setVolumeM3] = useState<string>('86.0');

  useEffect(() => {
    if (!isOpen) return;
    if (isCreate) {
      setIsEditMode(true);
      setVehicleType('tractor');
      setMakeModel('');
      setPlateNumber('');
      setStsNumber('');
      setCapacityTon('20.0');
      setVolumeM3('86.0');
    } else if (vehicle) {
      setIsEditMode(initialEditMode);
      setVehicleType(vehicle.type || 'tractor');
      setMakeModel(vehicle.make_model || '');
      setPlateNumber(vehicle.plate_number || '');
      setStsNumber(vehicle.sts_number || '');
      setCapacityTon(String(vehicle.capacity_ton || '20.0'));
      setVolumeM3(String(vehicle.volume_m3 || '86.0'));
    }
  }, [isOpen, vehicle, isCreate, initialEditMode]);

  const copyToClipboard = (text: string, key: string, label: string) => {
    if (!text || text === '-' || text === '—') return;
    void navigator.clipboard.writeText(text);
    setCopiedKey(key);
    onNotify?.('success', `${label} скопировано в буфер`);
    setTimeout(() => setCopiedKey(null), 1500);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!makeModel.trim()) {
      onNotify?.('error', 'Укажите марку и модель ТС');
      return;
    }
    if (!plateNumber.trim()) {
      onNotify?.('error', 'Укажите госномер ТС');
      return;
    }

    setIsSubmitting(true);
    try {
      if (isCreate) {
        await api.createVehicle({
          type: vehicleType as 'tractor' | 'trailer',
          make_model: makeModel.trim(),
          plate_number: plateNumber.trim().toUpperCase(),
          sts_number: stsNumber.trim(),
          capacity_ton: parseFloat(capacityTon) || 20.0,
          volume_m3: parseFloat(volumeM3) || 86.0,
        });
        onNotify?.('success', `ТС «${plateNumber.trim().toUpperCase()}» успешно добавлено`);
      } else if (vehicle) {
        await api.updateVehicle(vehicle.id, {
          type: vehicleType as 'tractor' | 'trailer',
          make_model: makeModel.trim(),
          plate_number: plateNumber.trim().toUpperCase(),
          sts_number: stsNumber.trim(),
          capacity_ton: parseFloat(capacityTon) || 20.0,
          volume_m3: parseFloat(volumeM3) || 86.0,
        });
        onNotify?.('success', `Данные ТС «${plateNumber.trim().toUpperCase()}» обновлены`);
      }
      onSaved();
      onClose();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка сохранения данных ТС');
    } finally {
      setIsSubmitting(false);
    }
  };

  const title = isCreate
    ? 'Добавление транспортного средства'
    : isEditMode
    ? `Редактирование ТС: ${vehicle?.plate_number}`
    : `Карточка ТС: ${vehicle?.plate_number}`;

  return (
    <Modal isOpen={isOpen} onClose={onClose} title={title}>
      <div className="p-4 space-y-4 text-xs">
        {!isCreate && !isEditMode && (
          <div className="flex items-center justify-between pb-1">
            <Badge variant="neutral">
              {vehicle?.type === 'tractor' ? 'Тягач (Грузовик)' : 'Полуприцеп'}
            </Badge>
            <Button
              variant="pill"
              size="sm"
              onClick={() => setIsEditMode(true)}
              className="h-6 text-xs gap-1 font-medium"
            >
              <Pencil className="w-3 h-3" />
              <span>Изменить</span>
            </Button>
          </div>
        )}

        {isEditMode ? (
          /* Форма создания или редактирования */
          <form onSubmit={handleSubmit} className="space-y-3">
            <div>
              <label className="font-medium text-[var(--text-primary)] block mb-1.5">
                Тип транспортного средства *
              </label>
              <SegmentedControl
                items={[
                  { id: 'tractor', label: 'Тягач' },
                  { id: 'trailer', label: 'Полуприцеп' },
                ]}
                value={vehicleType}
                onChange={setVehicleType}
                className="w-full"
              />
            </div>

            <div>
              <label className="font-medium text-[var(--text-primary)] block mb-1">
                Марка и модель *
              </label>
              <Input
                value={makeModel}
                onChange={(e) => setMakeModel(e.target.value)}
                placeholder="напр. KAMAZ-5490 Neo / Schmitz SKO"
                required
                className="h-8 text-xs"
              />
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Госномер *</label>
                <Input
                  value={plateNumber}
                  onChange={(e) => setPlateNumber(e.target.value)}
                  placeholder="А 123 ВС 116"
                  required
                  className="h-8 text-xs font-mono uppercase"
                />
              </div>
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">Номер СТС</label>
                <Input
                  value={stsNumber}
                  onChange={(e) => setStsNumber(e.target.value)}
                  placeholder="16 23 456789"
                  className="h-8 text-xs font-mono"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">
                  Грузоподъёмность (т)
                </label>
                <Input
                  value={capacityTon}
                  onChange={(e) => setCapacityTon(e.target.value)}
                  type="number"
                  step="0.5"
                  placeholder="20.0"
                  className="h-8 text-xs font-mono"
                />
              </div>
              <div>
                <label className="font-medium text-[var(--text-primary)] block mb-1">
                  Объём кузова (м³)
                </label>
                <Input
                  value={volumeM3}
                  onChange={(e) => setVolumeM3(e.target.value)}
                  type="number"
                  step="1"
                  placeholder="86.0"
                  className="h-8 text-xs font-mono"
                />
              </div>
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
                {isSubmitting ? 'Сохранение...' : isCreate ? 'Добавить ТС' : 'Сохранить изменения'}
              </Button>
            </div>
          </form>
        ) : (
          /* Режим быстрого просмотра с копированием */
          <div className="space-y-2.5 text-xs">
            <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
              <div>
                <span className="text-[11px] text-[var(--text-tertiary)] block">Марка и модель</span>
                <span className="font-semibold text-sm text-[var(--text-primary)]">
                  {vehicle?.make_model}
                </span>
              </div>
              <button
                type="button"
                onClick={() => copyToClipboard(vehicle?.make_model || '', 'v-model', 'Модель ТС')}
                className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                title="Скопировать марку"
              >
                {copiedKey === 'v-model' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
              </button>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Госномер</span>
                  <span className="font-mono font-semibold text-sm text-[var(--text-primary)]">
                    {vehicle?.plate_number}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => copyToClipboard(vehicle?.plate_number || '', 'v-plate', 'Госномер')}
                  className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                  title="Скопировать госномер"
                >
                  {copiedKey === 'v-plate' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                </button>
              </div>

              <div className="flex items-center justify-between p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)]">
                <div>
                  <span className="text-[11px] text-[var(--text-tertiary)] block">Номер СТС</span>
                  <span className="font-mono font-medium text-[var(--text-primary)]">
                    {vehicle?.sts_number || '—'}
                  </span>
                </div>
                {vehicle?.sts_number && (
                  <button
                    type="button"
                    onClick={() => copyToClipboard(vehicle.sts_number, 'v-sts', 'Номер СТС')}
                    className="p-1.5 rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] transition-colors cursor-pointer"
                    title="Скопировать СТС"
                  >
                    {copiedKey === 'v-sts' ? <Check className="w-4 h-4 text-emerald-500" /> : <Copy className="w-4 h-4" />}
                  </button>
                )}
              </div>
            </div>

            <div className="p-2.5 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <span className="text-[11px] text-[var(--text-tertiary)] block">Характеристики</span>
                <span className="font-mono text-xs text-[var(--text-secondary)]">
                  Грузоподъёмность {vehicle?.capacity_ton} т • Объём {vehicle?.volume_m3} м³
                </span>
              </div>
            </div>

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
