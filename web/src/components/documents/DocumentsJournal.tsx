import React, { useState, useEffect } from 'react';
import type { DocumentItem } from '../../types';
import { Badge } from '../ui/Badge';
import { EmptyState } from '../ui/EmptyState';
import { FileDown, FileText, CheckCircle2, Filter, Eye, Loader2, X } from 'lucide-react';
import { api } from '../../lib/api';

export interface DocumentsJournalProps {
  documents: DocumentItem[];
  searchQuery: string;
  isLoading?: boolean;
}

export const DocumentsJournal: React.FC<DocumentsJournalProps> = ({
  documents,
  searchQuery,
  isLoading = false,
}) => {
  const [typeFilter, setTypeFilter] = useState<string>('all');
  const [selectedDocForPreview, setSelectedDocForPreview] = useState<DocumentItem | null>(null);
  const [previewBlobUrl, setPreviewBlobUrl] = useState<string | null>(null);
  const [isPreviewLoading, setIsPreviewLoading] = useState<boolean>(false);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [downloadingKey, setDownloadingKey] = useState<string | null>(null);

  useEffect(() => {
    if (!selectedDocForPreview) {
      if (previewBlobUrl) {
        window.URL.revokeObjectURL(previewBlobUrl);
        setPreviewBlobUrl(null);
      }
      setPreviewError(null);
      return;
    }

    let isMounted = true;
    setIsPreviewLoading(true);
    setPreviewError(null);

    api.getDocumentBlobUrl(selectedDocForPreview.id, 'pdf')
      .then((url) => {
        if (isMounted) {
          setPreviewBlobUrl(url);
        }
      })
      .catch((err) => {
        if (isMounted) {
          console.error('Failed to load PDF preview:', err);
          setPreviewError(err.message || 'Не удалось загрузить PDF для предпросмотра');
        }
      })
      .finally(() => {
        if (isMounted) {
          setIsPreviewLoading(false);
        }
      });

    return () => {
      isMounted = false;
      if (previewBlobUrl) {
        window.URL.revokeObjectURL(previewBlobUrl);
      }
    };
  }, [selectedDocForPreview]);

  const handleDownload = async (doc: DocumentItem, format: 'pdf' | 'docx', e?: React.MouseEvent) => {
    e?.stopPropagation();
    const key = `${doc.id}_${format}`;
    setDownloadingKey(key);
    try {
      const filename = `${doc.type}_${doc.doc_number}.${format}`;
      await api.downloadDocument(doc.id, format, filename);
    } catch (err: any) {
      console.error('Download error:', err);
      alert(err.message || 'Ошибка скачивания файла');
    } finally {
      setDownloadingKey(null);
    }
  };

  const filteredDocs = documents.filter((doc) => {
    const q = searchQuery.toLowerCase().trim();
    const matchSearch =
      !q ||
      doc.doc_number.toLowerCase().includes(q) ||
      doc.type.toLowerCase().includes(q);

    if (typeFilter === 'all') return matchSearch;
    return matchSearch && doc.type === typeFilter;
  });

  const getDocTypeBadge = (type: string) => {
    switch (type) {
      case 'order_agreement':
        return <Badge variant="warning">Договор-заявка</Badge>;
      case 'labor_contract':
        return <Badge variant="success">Трудовой договор</Badge>;
      case 'vehicle_lease':
        return <Badge variant="amber">Аренда ТС</Badge>;
      default:
        return <Badge>{type}</Badge>;
    }
  };

  const getDocTitle = (type: string) => {
    switch (type) {
      case 'order_agreement':
        return 'Договор-заявка на перевозку груза';
      case 'labor_contract':
        return 'Трудовой договор с водителем-экспедитором';
      case 'vehicle_lease':
        return 'Договор аренды ТС без экипажа';
      default:
        return 'Юридический документ';
    }
  };

  const formatDate = (iso: string) => {
    if (!iso) return '-';
    try {
      const d = new Date(iso);
      return d.toLocaleDateString('ru-RU', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      });
    } catch {
      return iso;
    }
  };

  return (
    <div className="flex flex-col h-full bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] overflow-hidden shadow-xs">
      {/* Верхняя панель фильтров */}
      <div className="px-4 py-2.5 border-b border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between gap-3 bg-[#F4F5F6] dark:bg-[#16181B] text-xs">
        <div className="flex items-center gap-1.5 overflow-x-auto">
          <span className="text-[#5A606D] dark:text-[#9DA4B0] font-medium mr-1 flex items-center gap-1">
            <Filter className="w-3.5 h-3.5 text-amber-500" /> Тип:
          </span>
          {[
            { id: 'all', label: 'Все документы', count: documents.length },
            { id: 'order_agreement', label: 'Договоры-заявки', count: documents.filter((d) => d.type === 'order_agreement').length },
            { id: 'labor_contract', label: 'Трудовые', count: documents.filter((d) => d.type === 'labor_contract').length },
            { id: 'vehicle_lease', label: 'Аренда ТС', count: documents.filter((d) => d.type === 'vehicle_lease').length },
          ].map((tab) => (
            <button
              key={tab.id}
              onClick={() => setTypeFilter(tab.id)}
              className={`px-2.5 py-1 rounded-md text-xs font-medium transition-colors cursor-pointer flex items-center gap-1.5 ${
                typeFilter === tab.id
                  ? 'bg-amber-500 text-white shadow-xs font-semibold'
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

        <div className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0] font-mono shrink-0">
          Сформировано: <strong className="text-[#181A1F] dark:text-[#EAECEF]">{filteredDocs.length}</strong>
        </div>
      </div>

      {/* Таблица реестра документов */}
      <div className="flex-1 overflow-auto">
        <table className="w-full text-left border-collapse text-xs">
          <thead className="bg-[#F4F5F6] dark:bg-[#16181B] sticky top-0 z-10 text-[11px] font-semibold text-[#5A606D] dark:text-[#9DA4B0] uppercase tracking-wider border-b border-[#E5E7EB] dark:border-[#2E333D]">
            <tr>
              <th className="py-2.5 px-3 w-44">Номер / Тип</th>
              <th className="py-2.5 px-3">Наименование документа</th>
              <th className="py-2.5 px-3 w-36">Дата генерации</th>
              <th className="py-2.5 px-3 w-32">Статус</th>
              <th className="py-2.5 px-3 w-56 text-right">Скачать оригинал</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[#E5E7EB] dark:divide-[#2E333D]">
            {isLoading ? (
              <tr>
                <td colSpan={5} className="text-center py-12 text-[#88909E] dark:text-[#636B78]">
                  Загрузка архива документов...
                </td>
              </tr>
            ) : filteredDocs.length === 0 ? (
              <tr>
                <td colSpan={5} className="p-0">
                  <EmptyState
                    icon={FileText}
                    title="Документы не найдены"
                    description="Сформируйте первый договор из ленты заявок"
                    className="py-12"
                  />
                </td>
              </tr>
            ) : (
              filteredDocs.map((doc) => {
                const isPdfDownloading = downloadingKey === `${doc.id}_pdf`;
                const isDocxDownloading = downloadingKey === `${doc.id}_docx`;

                return (
                  <tr
                    key={doc.id}
                    onClick={() => setSelectedDocForPreview(doc)}
                    className="h-10 hover:bg-amber-50/50 dark:hover:bg-amber-950/20 transition-colors cursor-pointer group"
                    title="Нажмите для предпросмотра договора"
                  >
                    <td className="py-1.5 px-3">
                      <div className="font-mono font-bold text-xs text-[#181A1F] dark:text-[#EAECEF] group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors">
                        {doc.doc_number}
                      </div>
                      <div className="mt-0.5">{getDocTypeBadge(doc.type)}</div>
                    </td>

                    <td className="py-1.5 px-3 font-medium text-[13px] text-[#181A1F] dark:text-[#EAECEF]">
                      <div className="flex items-center gap-1.5">
                        <FileText className="w-3.5 h-3.5 text-amber-500 shrink-0" />
                        <span className="truncate">{getDocTitle(doc.type)}</span>
                      </div>
                      {doc.order_id && (
                        <span className="text-[10px] text-[#88909E] dark:text-[#636B78] font-mono block">
                          Привязан к рейсу АТИ
                        </span>
                      )}
                    </td>

                    <td className="py-1.5 px-3 text-[#5A606D] dark:text-[#9DA4B0] font-mono text-[11px]">
                      {formatDate(doc.created_at)}
                    </td>

                    <td className="py-1.5 px-3">
                      <span className="inline-flex items-center gap-1 text-[11px] text-[#15803D] dark:text-[#22C55E] font-medium font-mono">
                        <CheckCircle2 className="w-3.5 h-3.5" />
                        Сформирован
                      </span>
                    </td>

                    <td className="py-1.5 px-3 text-right" onClick={(e) => e.stopPropagation()}>
                      <div className="flex items-center justify-end gap-1.5">
                        <button
                          type="button"
                          onClick={() => setSelectedDocForPreview(doc)}
                          className="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] text-[#5A606D] dark:text-[#9DA4B0] hover:text-[#181A1F] dark:hover:text-[#EAECEF] hover:bg-black/5 dark:hover:bg-white/5 transition-colors cursor-pointer"
                          title="Быстрый предпросмотр документа"
                        >
                          <Eye className="w-3.5 h-3.5 text-amber-500" />
                          Просмотр
                        </button>
                        <button
                          type="button"
                          onClick={(e) => handleDownload(doc, 'pdf', e)}
                          disabled={isPdfDownloading}
                          className="inline-flex items-center gap-1 px-2.5 py-1 text-xs font-semibold rounded-lg bg-amber-500 hover:bg-amber-600 text-white transition-colors cursor-pointer shadow-xs disabled:opacity-50"
                          title="Скачать PDF А4 с наложенной печатью и подписью"
                        >
                          {isPdfDownloading ? (
                            <Loader2 className="w-3.5 h-3.5 animate-spin" />
                          ) : (
                            <FileDown className="w-3.5 h-3.5" />
                          )}
                          PDF
                        </button>
                        <button
                          type="button"
                          onClick={(e) => handleDownload(doc, 'docx', e)}
                          disabled={isDocxDownloading}
                          className="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] hover:bg-black/5 dark:hover:bg-white/5 transition-colors cursor-pointer disabled:opacity-50"
                          title="Скачать редактируемый Microsoft Word (.docx)"
                        >
                          {isDocxDownloading ? (
                            <Loader2 className="w-3.5 h-3.5 animate-spin" />
                          ) : null}
                          DOCX
                        </button>
                      </div>
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Модальное окно предпросмотра договора */}
      {selectedDocForPreview && (
        <div className="fixed inset-0 z-50 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4">
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] shadow-2xl w-full max-w-4xl h-[90vh] flex flex-col overflow-hidden animate-in fade-in-50 duration-150">
            {/* Шапка модалки */}
            <div className="px-5 py-3 border-b border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between bg-[#F4F5F6] dark:bg-[#16181B] shrink-0">
              <div className="flex items-center gap-3">
                <FileText className="w-5 h-5 text-amber-500" />
                <div>
                  <div className="flex items-center gap-2">
                    <h3 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF] font-mono">
                      {selectedDocForPreview.doc_number}
                    </h3>
                    {getDocTypeBadge(selectedDocForPreview.type)}
                  </div>
                  <p className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0] mt-0.5">
                    {getDocTitle(selectedDocForPreview.type)} • Сформирован: {formatDate(selectedDocForPreview.created_at)}
                  </p>
                </div>
              </div>

              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => handleDownload(selectedDocForPreview, 'pdf')}
                  disabled={downloadingKey === `${selectedDocForPreview.id}_pdf`}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-lg bg-amber-500 hover:bg-amber-600 text-white transition-colors cursor-pointer shadow-xs"
                >
                  <FileDown className="w-3.5 h-3.5" />
                  Скачать PDF
                </button>
                <button
                  type="button"
                  onClick={() => handleDownload(selectedDocForPreview, 'docx')}
                  disabled={downloadingKey === `${selectedDocForPreview.id}_docx`}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg border border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] hover:bg-black/5 dark:hover:bg-white/5 transition-colors cursor-pointer"
                >
                  DOCX
                </button>
                <button
                  type="button"
                  onClick={() => setSelectedDocForPreview(null)}
                  className="p-1.5 rounded-lg text-[#5A606D] dark:text-[#9DA4B0] hover:text-[#181A1F] dark:hover:text-[#EAECEF] hover:bg-black/5 dark:hover:bg-white/5 cursor-pointer ml-2"
                >
                  <X className="w-4 h-4" />
                </button>
              </div>
            </div>

            {/* Тело модалки: Встроенный PDF просмотрщик */}
            <div className="flex-1 bg-[#2B2B2B] relative flex items-center justify-center overflow-hidden">
              {isPreviewLoading && (
                <div className="flex flex-col items-center gap-2 text-white/70">
                  <Loader2 className="w-8 h-8 animate-spin text-amber-500" />
                  <span className="text-xs font-medium">Загрузка документа...</span>
                </div>
              )}

              {previewError && !isPreviewLoading && (
                <div className="p-6 text-center max-w-md bg-white dark:bg-[#1C1F24] rounded-xl border border-rose-200 dark:border-rose-900/50 shadow-lg">
                  <p className="text-rose-600 dark:text-rose-400 text-xs font-medium mb-3">
                    {previewError}
                  </p>
                  <div className="flex justify-center gap-2">
                    <button
                      onClick={() => handleDownload(selectedDocForPreview, 'pdf')}
                      className="px-3 py-1.5 text-xs font-semibold rounded-lg bg-amber-500 hover:bg-amber-600 text-white cursor-pointer"
                    >
                      Скачать файл напрямую
                    </button>
                  </div>
                </div>
              )}

              {previewBlobUrl && !isPreviewLoading && (
                <iframe
                  src={previewBlobUrl}
                  title={`Документ ${selectedDocForPreview.doc_number}`}
                  className="w-full h-full border-none"
                />
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
