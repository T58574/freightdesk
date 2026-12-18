import React from 'react';
import { RefreshCw, Check, AlertTriangle } from 'lucide-react';
import type { CargoOwner, CompareDiffItem } from '../../types';
import { Modal } from '../ui/Modal';
import { Button } from '../ui/Button';

export interface CompareOwnerModalProps {
  isOpen: boolean;
  onClose: () => void;
  owner: CargoOwner | null;
  isComparing: boolean;
  diffs: CompareDiffItem[];
}

export const CompareOwnerModal: React.FC<CompareOwnerModalProps> = ({
  isOpen,
  onClose,
  owner,
  isComparing,
  diffs,
}) => {
  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={`Сравнение контрагента с ATI.SU: ${owner?.name || ''}`}
    >
      <div className="p-4 space-y-4 text-xs">
        {isComparing ? (
          <div className="flex items-center justify-center p-8 text-[var(--text-secondary)] gap-2">
            <RefreshCw className="w-4 h-4 animate-spin text-[var(--text-primary)]" />
            <span>Запрос актуального паспорта фирмы из шлюза ATI.SU...</span>
          </div>
        ) : diffs.length === 0 ? (
          <div className="p-6 text-center text-emerald-500 bg-emerald-500/10 border border-emerald-500/20 rounded-xl">
            <Check className="w-8 h-8 mx-auto mb-2 opacity-90" />
            <p className="font-semibold text-sm">Расхождений не обнаружено</p>
            <p className="text-xs mt-1 text-[var(--text-secondary)]">
              Локальные данные полностью совпадают со свежими записями биржи ATI.SU.
            </p>
          </div>
        ) : (
          <div>
            <div className="p-3 bg-amber-500/10 border border-amber-500/20 rounded-xl text-amber-600 dark:text-amber-400 mb-3 flex items-center gap-2">
              <AlertTriangle className="w-4 h-4 shrink-0 text-amber-500" />
              <span>Обнаружены изменения в карточке контрагента на бирже:</span>
            </div>
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-[var(--border-subtle)] text-[var(--text-secondary)] text-[11px]">
                  <th className="py-2 px-2">Параметр</th>
                  <th className="py-2 px-2">В вашей базе</th>
                  <th className="py-2 px-2">Сейчас на ATI.SU</th>
                  <th className="py-2 px-2">Статус</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-subtle)]">
                {diffs.map((d, idx) => (
                  <tr key={idx} className="hover:bg-[var(--bg-elevated)] transition-colors">
                    <td className="py-2 px-2 font-medium text-[var(--text-primary)]">
                      {d.param}
                    </td>
                    <td className="py-2 px-2 text-[var(--text-secondary)]">{d.local_val}</td>
                    <td className="py-2 px-2 font-semibold text-[var(--text-primary)]">
                      {d.live_val}
                    </td>
                    <td className="py-2 px-2">
                      <span
                        className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                          d.severity === 'danger'
                            ? 'bg-red-500/10 text-red-500 border border-red-500/20'
                            : d.severity === 'warn'
                            ? 'bg-amber-500/10 text-amber-500 border border-amber-500/20'
                            : 'bg-emerald-500/10 text-emerald-500 border border-emerald-500/20'
                        }`}
                      >
                        {d.status}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <div className="flex justify-end pt-3 border-t border-[var(--border-subtle)]">
          <Button variant="outline" size="sm" onClick={onClose}>
            Закрыть
          </Button>
        </div>
      </div>
    </Modal>
  );
};
