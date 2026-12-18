import React, { useState } from 'react';
import type { Driver, Vehicle } from '../../types';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';
import { EmptyState } from '../ui/EmptyState';
import { UserCheck, Truck, Plus, Trash2, Pencil, Shield } from 'lucide-react';
import { api } from '../../lib/api';
import { DriverModal } from './DriverModal';
import { VehicleModal } from './VehicleModal';

export interface DriversViewProps {
  drivers: Driver[];
  vehicles: Vehicle[];
  onRefresh?: () => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const DriversView: React.FC<DriversViewProps> = ({
  drivers,
  vehicles,
  onRefresh,
  onNotify,
}) => {
  // Модалка водителя
  const [driverModalOpen, setDriverModalOpen] = useState<boolean>(false);
  const [selectedDriver, setSelectedDriver] = useState<Driver | null>(null);
  const [driverEditMode, setDriverEditMode] = useState<boolean>(false);

  // Модалка ТС
  const [vehicleModalOpen, setVehicleModalOpen] = useState<boolean>(false);
  const [selectedVehicle, setSelectedVehicle] = useState<Vehicle | null>(null);
  const [vehicleEditMode, setVehicleEditMode] = useState<boolean>(false);

  const handleOpenDriver = (driver: Driver | null, editMode: boolean = false) => {
    setSelectedDriver(driver);
    setDriverEditMode(editMode);
    setDriverModalOpen(true);
  };

  const handleOpenVehicle = (vehicle: Vehicle | null, editMode: boolean = false) => {
    setSelectedVehicle(vehicle);
    setVehicleEditMode(editMode);
    setVehicleModalOpen(true);
  };

  const handleDeleteDriver = async (id: string, name: string) => {
    if (!window.confirm(`Удалить водителя «${name}»?`)) return;
    try {
      await api.deleteDriver(id);
      onNotify?.('success', `Водитель «${name}» удален`);
      onRefresh?.();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления водителя');
    }
  };

  const handleDeleteVehicle = async (id: string, plate: string) => {
    if (!window.confirm(`Удалить ТС «${plate}»?`)) return;
    try {
      await api.deleteVehicle(id);
      onNotify?.('success', `ТС «${plate}» удалено`);
      onRefresh?.();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления ТС');
    }
  };

  return (
    <div className="flex-1 flex flex-col h-full bg-[var(--bg-canvas)] overflow-auto p-5 space-y-5 text-[var(--text-primary)]">
      {/* Секция: Водители */}
      <div className="bg-[var(--bg-surface)] rounded-2xl border border-[var(--border-subtle)] overflow-hidden shadow-xs">
        <div className="px-5 py-3 border-b border-[var(--border-subtle)] flex items-center justify-between bg-[var(--bg-surface)]">
          <div className="flex items-center gap-2.5">
            <UserCheck className="w-4 h-4 text-[var(--text-primary)]" />
            <h3 className="text-sm font-semibold text-[var(--text-primary)]">
              Водительский состав
            </h3>
            <span className="font-mono text-xs px-2.5 py-0.5 rounded-full bg-[var(--bg-elevated)] text-[var(--text-secondary)] font-medium border border-[var(--border-subtle)]">
              {drivers.length}
            </span>
          </div>

          <Button
            variant="pill"
            size="sm"
            onClick={() => handleOpenDriver(null, true)}
            className="h-8 text-xs gap-1.5 font-medium"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>Добавить водителя</span>
          </Button>
        </div>

        <div className="overflow-auto">
          <table className="w-full text-left border-collapse text-xs">
            <thead className="bg-[var(--bg-surface)] text-[11px] font-medium text-[var(--text-secondary)] border-b border-[var(--border-subtle)]">
              <tr>
                <th className="py-2.5 px-4">ФИО Водителя</th>
                <th className="py-2.5 px-3">Телефон</th>
                <th className="py-2.5 px-3">Паспортные данные</th>
                <th className="py-2.5 px-3">ВУ (Права)</th>
                <th className="py-2.5 px-3 w-28">Статус</th>
                <th className="py-2.5 px-4 w-20 text-right">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)]">
              {drivers.length === 0 ? (
                <tr>
                  <td colSpan={6} className="p-0">
                    <EmptyState
                      icon={UserCheck}
                      title="Водители еще не добавлены"
                      description="Нажмите «Добавить водителя» для создания новой карточки"
                      className="py-10"
                    />
                  </td>
                </tr>
              ) : (
                drivers.map((d) => (
                  <tr
                    key={d.id}
                    onClick={() => handleOpenDriver(d, false)}
                    className="h-10 hover:bg-[var(--bg-elevated)] transition-colors cursor-pointer"
                    title="Нажмите для просмотра полных данных и копирования"
                  >
                    <td className="py-2 px-4 font-medium text-xs text-[var(--text-primary)]">
                      {d.full_name}
                    </td>
                    <td className="py-2 px-3 font-mono text-[var(--text-secondary)]">
                      {d.phone || '—'}
                    </td>
                    <td className="py-2 px-3 font-mono">
                      {d.passport_series_num ? (
                        <span className="text-[var(--text-primary)]">
                          {d.passport_series_num.slice(0, 5)} ••••••
                        </span>
                      ) : (
                        <span className="text-[var(--text-tertiary)] italic flex items-center gap-1">
                          <Shield className="w-3 h-3 text-emerald-500" /> AES-256
                        </span>
                      )}
                    </td>
                    <td className="py-2 px-3 font-mono text-[var(--text-secondary)]">
                      {d.license_number || '—'}
                    </td>
                    <td className="py-2 px-3">
                      <Badge variant={d.status === 'on_trip' ? 'warning' : 'success'} withDot>
                        {d.status === 'on_trip' ? 'В рейсе' : 'Активен'}
                      </Badge>
                    </td>
                    <td className="py-2 px-4 text-right">
                      <div className="flex items-center justify-end gap-1">
                        <button
                          type="button"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleOpenDriver(d, true);
                          }}
                          title="Редактировать водителя"
                          className="p-1 rounded-full hover:bg-[var(--bg-surface)] text-[var(--text-tertiary)] hover:text-[var(--text-primary)] transition-colors cursor-pointer"
                        >
                          <Pencil className="w-3.5 h-3.5" />
                        </button>
                        <button
                          type="button"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDeleteDriver(d.id, d.full_name);
                          }}
                          title="Удалить водителя"
                          className="p-1 rounded-full hover:bg-red-500/10 text-[var(--text-tertiary)] hover:text-red-500 transition-colors cursor-pointer"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Секция: Транспортные средства */}
      <div className="bg-[var(--bg-surface)] rounded-2xl border border-[var(--border-subtle)] overflow-hidden shadow-xs">
        <div className="px-5 py-3 border-b border-[var(--border-subtle)] flex items-center justify-between bg-[var(--bg-surface)]">
          <div className="flex items-center gap-2.5">
            <Truck className="w-4 h-4 text-[var(--text-primary)]" />
            <h3 className="text-sm font-semibold text-[var(--text-primary)]">
              Автопарк и спецтехника
            </h3>
            <span className="font-mono text-xs px-2.5 py-0.5 rounded-full bg-[var(--bg-elevated)] text-[var(--text-secondary)] font-medium border border-[var(--border-subtle)]">
              {vehicles.length}
            </span>
          </div>

          <Button
            variant="pill"
            size="sm"
            onClick={() => handleOpenVehicle(null, true)}
            className="h-8 text-xs gap-1.5 font-medium"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>Добавить ТС</span>
          </Button>
        </div>

        <div className="overflow-auto">
          <table className="w-full text-left border-collapse text-xs">
            <thead className="bg-[var(--bg-surface)] text-[11px] font-medium text-[var(--text-secondary)] border-b border-[var(--border-subtle)]">
              <tr>
                <th className="py-2.5 px-4">Тип ТС</th>
                <th className="py-2.5 px-3">Марка и модель</th>
                <th className="py-2.5 px-3">Госномер</th>
                <th className="py-2.5 px-3">Номер СТС</th>
                <th className="py-2.5 px-3">Тоннаж / Объём</th>
                <th className="py-2.5 px-4 w-20 text-right">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)]">
              {vehicles.length === 0 ? (
                <tr>
                  <td colSpan={6} className="p-0">
                    <EmptyState
                      icon={Truck}
                      title="ТС еще не добавлены"
                      description="Нажмите «Добавить ТС» для внесения в автопарк"
                      className="py-10"
                    />
                  </td>
                </tr>
              ) : (
                vehicles.map((v) => (
                  <tr
                    key={v.id}
                    onClick={() => handleOpenVehicle(v, false)}
                    className="h-10 hover:bg-[var(--bg-elevated)] transition-colors cursor-pointer"
                    title="Нажмите для просмотра полных данных и копирования"
                  >
                    <td className="py-2 px-4">
                      <Badge variant="neutral">
                        {v.type === 'tractor' ? 'Тягач' : 'Полуприцеп'}
                      </Badge>
                    </td>
                    <td className="py-2 px-3 font-medium text-xs text-[var(--text-primary)]">
                      {v.make_model}
                    </td>
                    <td className="py-2 px-3 font-mono font-semibold text-[var(--text-primary)]">
                      {v.plate_number}
                    </td>
                    <td className="py-2 px-3 font-mono text-[var(--text-secondary)]">
                      {v.sts_number || '—'}
                    </td>
                    <td className="py-2 px-3 font-mono text-[var(--text-secondary)]">
                      {v.capacity_ton} т / {v.volume_m3} м³
                    </td>
                    <td className="py-2 px-4 text-right">
                      <div className="flex items-center justify-end gap-1">
                        <button
                          type="button"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleOpenVehicle(v, true);
                          }}
                          title="Редактировать ТС"
                          className="p-1 rounded-full hover:bg-[var(--bg-surface)] text-[var(--text-tertiary)] hover:text-[var(--text-primary)] transition-colors cursor-pointer"
                        >
                          <Pencil className="w-3.5 h-3.5" />
                        </button>
                        <button
                          type="button"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDeleteVehicle(v.id, v.plate_number);
                          }}
                          title="Удалить ТС"
                          className="p-1 rounded-full hover:bg-red-500/10 text-[var(--text-tertiary)] hover:text-red-500 transition-colors cursor-pointer"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Единая модалка водителя */}
      <DriverModal
        isOpen={driverModalOpen}
        onClose={() => setDriverModalOpen(false)}
        driver={selectedDriver}
        initialEditMode={driverEditMode}
        onSaved={() => onRefresh?.()}
        onNotify={onNotify}
      />

      {/* Единая модалка ТС */}
      <VehicleModal
        isOpen={vehicleModalOpen}
        onClose={() => setVehicleModalOpen(false)}
        vehicle={selectedVehicle}
        initialEditMode={vehicleEditMode}
        onSaved={() => onRefresh?.()}
        onNotify={onNotify}
      />
    </div>
  );
};
