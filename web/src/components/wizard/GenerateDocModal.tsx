import React, { useState } from 'react';
import { Modal } from '../ui/Modal';
import { Button } from '../ui/Button';
import type { ATIOrder, Driver, Vehicle, GenerateDocRequest, GenerateDocResponse } from '../../types';
import { api } from '../../lib/api';
import { FileText, CheckCircle2, Download, ShieldCheck, FileCode } from 'lucide-react';

export interface GenerateDocModalProps {
  isOpen: boolean;
  onClose: () => void;
  preselectedOrder?: ATIOrder | null;
  drivers: Driver[];
  vehicles: Vehicle[];
  onDocumentCreated: (resp: GenerateDocResponse) => void;
}

export const GenerateDocModal: React.FC<GenerateDocModalProps> = ({
  isOpen,
  onClose,
  preselectedOrder,
  drivers,
  vehicles,
  onDocumentCreated,
}) => {
  const [docType, setDocType] = useState<'order_agreement' | 'labor_contract' | 'vehicle_lease'>(
    'order_agreement'
  );
  const [selectedDriverId, setSelectedDriverId] = useState<string>(
    preselectedOrder?.driver_id || (drivers.length > 0 ? drivers[0].id : '')
  );
  const [selectedTractorId, setSelectedTractorId] = useState<string>(
    preselectedOrder?.tractor_id || (vehicles.filter((v) => v.type === 'tractor')[0]?.id || '')
  );
  const [selectedTrailerId, setSelectedTrailerId] = useState<string>(
    preselectedOrder?.trailer_id || (vehicles.filter((v) => v.type === 'trailer')[0]?.id || '')
  );
  const [hasStamp, setHasStamp] = useState<boolean>(true);
  const [hasSignature, setHasSignature] = useState<boolean>(true);

  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [isDownloadingPdf, setIsDownloadingPdf] = useState<boolean>(false);
  const [isDownloadingDocx, setIsDownloadingDocx] = useState<boolean>(false);
  const [error, setError] = useState<string>('');
  const [createdDoc, setCreatedDoc] = useState<GenerateDocResponse | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedDriverId) {
      setError('Необходимо выбрать водителя');
      return;
    }

    setIsLoading(true);
    setError('');

    try {
      const payload: GenerateDocRequest = {
        doc_type: docType,
        driver_id: selectedDriverId,
        tractor_id: selectedTractorId || undefined,
        trailer_id: selectedTrailerId || undefined,
        order_id: preselectedOrder?.id,
        has_stamp: hasStamp,
        has_signature: hasSignature,
      };

      const res = await api.generateDocument(payload);
      setCreatedDoc(res);
      onDocumentCreated(res);
    } catch (err: any) {
      setError(err.message || 'Ошибка генерации документа');
    } finally {
      setIsLoading(false);
    }
  };

  const handleDownload = async (format: 'pdf' | 'docx') => {
    if (!createdDoc) return;
    const isPdf = format === 'pdf';
    if (isPdf) setIsDownloadingPdf(true);
    else setIsDownloadingDocx(true);

    try {
      const filename = `${createdDoc.document.type}_${createdDoc.document.doc_number}.${format}`;
      await api.downloadDocument(createdDoc.document.id, format, filename);
    } catch (err: any) {
      setError(`Ошибка скачивания: ${err.message}`);
    } finally {
      if (isPdf) setIsDownloadingPdf(false);
      else setIsDownloadingDocx(false);
    }
  };

  const handleResetAndClose = () => {
    setCreatedDoc(null);
    setError('');
    onClose();
  };

  const formatFileSize = (bytes?: number) => {
    if (!bytes || bytes <= 0) return 'Готов к печати';
    if (bytes < 1024) return `${bytes} Б`;
    return `${Math.round(bytes / 1024)} КБ`;
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleResetAndClose}
      title={createdDoc ? 'Документ успешно сформирован' : 'Генерация юридического договора'}
      subtitle={
        preselectedOrder
          ? `Привязка к рейсу ${preselectedOrder.order_number} (${preselectedOrder.route_from} ➔ ${preselectedOrder.route_to})`
          : 'Формирование документа А4 с ГОСТ-реквизитами и факсимиле'
      }
      maxWidth="lg"
    >
      {createdDoc ? (
        <div className="space-y-4 text-xs">
          <div className="p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 flex items-start gap-3">
            <CheckCircle2 className="w-5 h-5 text-emerald-600 dark:text-emerald-400 shrink-0 mt-0.5" />
            <div className="space-y-1">
              <p className="font-semibold text-sm text-zinc-900 dark:text-zinc-100">
                Договор № <span className="font-mono">{createdDoc.document.doc_number}</span> готов!
              </p>
              <p className="text-zinc-600 dark:text-zinc-400 text-xs">
                Юридические реквизиты, штрафные санкции УАТ РФ, печать и факсимиле наложены на сервере.
              </p>
              <div className="flex items-center gap-3 pt-1 text-[11px] font-mono text-zinc-500 dark:text-zinc-400">
                <span>PDF: {formatFileSize(createdDoc.pdf_size)}</span>
                <span>•</span>
                <span>Word: {formatFileSize(createdDoc.docx_size)}</span>
              </div>
            </div>
          </div>

          {error && (
            <div className="p-2.5 rounded-lg bg-red-500/10 border border-red-500/20 text-red-600 dark:text-red-400">
              {error}
            </div>
          )}

          <div className="flex gap-2 justify-end pt-2">
            <Button
              variant="primary"
              onClick={() => handleDownload('pdf')}
              isLoading={isDownloadingPdf}
            >
              <Download className="w-4 h-4 mr-1.5" />
              Скачать PDF ({formatFileSize(createdDoc.pdf_size)})
            </Button>
            <Button
              variant="secondary"
              onClick={() => handleDownload('docx')}
              isLoading={isDownloadingDocx}
            >
              <FileCode className="w-4 h-4 mr-1.5" />
              DOCX (Word)
            </Button>
            <Button variant="ghost" onClick={handleResetAndClose}>
              Закрыть
            </Button>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4 text-xs">
          {error && (
            <div className="p-2.5 rounded-lg bg-red-500/10 border border-red-500/20 text-red-600 dark:text-red-400">
              {error}
            </div>
          )}

          {/* Тип документа — лаконичный Segmented Control */}
          <div>
            <label className="block text-[11px] font-semibold text-zinc-500 dark:text-zinc-400 mb-1.5 uppercase tracking-wider">
              Тип юридического документа:
            </label>
            <div className="flex p-1 bg-zinc-100 dark:bg-zinc-800 rounded-lg gap-1 border border-zinc-200/50 dark:border-zinc-700/50">
              {[
                { id: 'order_agreement', label: 'Договор-заявка' },
                { id: 'labor_contract', label: 'Трудовой договор' },
                { id: 'vehicle_lease', label: 'Аренда ТС' },
              ].map((t) => {
                const isActive = docType === t.id;
                return (
                  <button
                    type="button"
                    key={t.id}
                    onClick={() => setDocType(t.id as any)}
                    className={`flex-1 py-1.5 px-3 rounded-md text-xs transition-all cursor-pointer text-center ${
                      isActive
                        ? 'bg-white dark:bg-zinc-900 text-zinc-900 dark:text-zinc-100 shadow-xs font-semibold'
                        : 'text-zinc-600 dark:text-zinc-400 hover:text-zinc-900 dark:hover:text-zinc-200'
                    }`}
                  >
                    {t.label}
                  </button>
                );
              })}
            </div>
          </div>

          {/* Водитель */}
          <div>
            <label className="block text-xs font-medium text-zinc-700 dark:text-zinc-300 mb-1">
              Водитель-экспедитор:
            </label>
            <select
              value={selectedDriverId}
              onChange={(e) => setSelectedDriverId(e.target.value)}
              className="w-full h-9 px-3 text-xs bg-white dark:bg-zinc-900 border border-zinc-300 dark:border-zinc-700 rounded-lg text-zinc-900 dark:text-zinc-100 focus:outline-none focus:ring-1 focus:ring-zinc-900 dark:focus:ring-zinc-100 cursor-pointer"
            >
              <option value="">-- Выберите водителя из реестра --</option>
              {drivers.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.full_name} ({d.phone})
                </option>
              ))}
            </select>
          </div>

          {/* Транспортные средства (Тягач и Прицеп) */}
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-medium text-zinc-700 dark:text-zinc-300 mb-1">
                Седельный тягач:
              </label>
              <select
                value={selectedTractorId}
                onChange={(e) => setSelectedTractorId(e.target.value)}
                className="w-full h-9 px-3 text-xs bg-white dark:bg-zinc-900 border border-zinc-300 dark:border-zinc-700 rounded-lg text-zinc-900 dark:text-zinc-100 focus:outline-none focus:ring-1 focus:ring-zinc-900 dark:focus:ring-zinc-100 cursor-pointer"
              >
                <option value="">Не назначен</option>
                {vehicles
                  .filter((v) => v.type === 'tractor')
                  .map((v) => (
                    <option key={v.id} value={v.id}>
                      {v.make_model} ({v.plate_number})
                    </option>
                  ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-medium text-zinc-700 dark:text-zinc-300 mb-1">
                Полуприцеп:
              </label>
              <select
                value={selectedTrailerId}
                onChange={(e) => setSelectedTrailerId(e.target.value)}
                className="w-full h-9 px-3 text-xs bg-white dark:bg-zinc-900 border border-zinc-300 dark:border-zinc-700 rounded-lg text-zinc-900 dark:text-zinc-100 focus:outline-none focus:ring-1 focus:ring-zinc-900 dark:focus:ring-zinc-100 cursor-pointer"
              >
                <option value="">Не назначен</option>
                {vehicles
                  .filter((v) => v.type === 'trailer')
                  .map((v) => (
                    <option key={v.id} value={v.id}>
                      {v.make_model} ({v.plate_number})
                    </option>
                  ))}
              </select>
            </div>
          </div>

          {/* Настройки факсимиле (Безопасность 152-ФЗ) */}
          <div className="p-3.5 rounded-xl bg-zinc-50 dark:bg-zinc-900/60 border border-zinc-200 dark:border-zinc-800 space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-zinc-900 dark:text-zinc-100 flex items-center gap-1.5">
                <ShieldCheck className="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
                Серверное факсимиле (152-ФЗ)
              </span>
              <span className="text-[10px] text-zinc-500 font-mono">
                Изоляция PNG
              </span>
            </div>

            <div className="flex items-center gap-6 pt-1">
              <label className="flex items-center gap-2 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={hasStamp}
                  onChange={(e) => setHasStamp(e.target.checked)}
                  className="rounded border-zinc-300 dark:border-zinc-700 text-zinc-900 focus:ring-zinc-500 cursor-pointer"
                />
                <span className="text-xs text-zinc-700 dark:text-zinc-300">Круглая печать организации</span>
              </label>

              <label className="flex items-center gap-2 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={hasSignature}
                  onChange={(e) => setHasSignature(e.target.checked)}
                  className="rounded border-zinc-300 dark:border-zinc-700 text-zinc-900 focus:ring-zinc-500 cursor-pointer"
                />
                <span className="text-xs text-zinc-700 dark:text-zinc-300">Факсимиле подписи руководителя</span>
              </label>
            </div>
          </div>

          {/* Кнопки действий */}
          <div className="flex justify-end gap-2 pt-3 border-t border-zinc-200 dark:border-zinc-800">
            <Button type="button" variant="ghost" onClick={handleResetAndClose}>
              Отмена
            </Button>
            <Button type="submit" variant="primary" isLoading={isLoading}>
              <FileText className="w-3.5 h-3.5 mr-1.5" />
              Сформировать договор (PDF + DOCX)
            </Button>
          </div>
        </form>
      )}
    </Modal>
  );
};
