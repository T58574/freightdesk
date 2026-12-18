import React, { useState, useEffect } from 'react';
import {
  X,
  Phone,
  MessageCircle,
  Mail,
  UserCheck,
  TrendingDown,
  Clock,
} from 'lucide-react';
import { api } from '../../lib/api';
import type { ATIOrder, ATIResponse, CounterOffer } from '../../types';
import { EmptyState } from '../ui/EmptyState';

interface CarrierResponsesModalProps {
  order: ATIOrder | null;
  isOpen: boolean;
  onClose: () => void;
  onSendEmailProposal?: (order: ATIOrder, carrier: { name: string; email?: string; phone?: string; price?: number }) => void;
  onNotify?: (type: 'success' | 'error' | 'info' | 'warning', title: string, message: string) => void;
}

export const CarrierResponsesModal: React.FC<CarrierResponsesModalProps> = ({
  order,
  isOpen,
  onClose,
  onSendEmailProposal,
  onNotify,
}) => {
  if (!isOpen || !order) return null;

  const [activeTab, setActiveTab] = useState<'responses' | 'offers'>('responses');
  const [loading, setLoading] = useState(true);
  const [responses, setResponses] = useState<ATIResponse[]>([]);
  const [offers, setOffers] = useState<CounterOffer[]>([]);

  const loadId = order.ati_order_id || order.id;

  useEffect(() => {
    let mounted = true;
    setLoading(true);

    Promise.all([
      api.getLoadResponses(loadId).catch((err: any) => {
        onNotify?.('error', 'Ошибка', err.message || 'Не удалось загрузить отклики');
        return { success: false, responses: [] };
      }),
      api.getLoadCounterOffers(loadId).catch((err: any) => {
        onNotify?.('error', 'Ошибка', err.message || 'Не удалось загрузить встречные предложения');
        return { success: false, offers: [] };
      }),
    ]).then(([respsRes, offersRes]) => {
      if (!mounted) return;
      if (respsRes.success && respsRes.responses) {
        setResponses(respsRes.responses);
      }
      if (offersRes.success && offersRes.offers) {
        setOffers(offersRes.offers);
      }
      setLoading(false);
    });

    return () => {
      mounted = false;
    };
  }, [loadId]);

  const cleanPhoneForWhatsApp = (phone: string) => {
    const digits = phone.replace(/\D/g, '');
    if (digits.length === 11 && digits.startsWith('8')) {
      return '7' + digits.slice(1);
    }
    if (digits.length === 10) {
      return '7' + digits;
    }
    return digits;
  };

  const getWhatsAppLink = (carrierName: string, phone: string, price: number) => {
    const cleanPhone = cleanPhoneForWhatsApp(phone);
    const msg = encodeURIComponent(
      `Здравствуйте, ${carrierName}! По заявке ${order.route_from} ➔ ${order.route_to} (${order.order_number}). Вы откликались на сумму ${price > 0 ? `${price.toLocaleString()} ₽` : 'по согласованию'}. Машина свободна?`
    );
    return `https://wa.me/${cleanPhone}?text=${msg}`;
  };

  const handleEmailProposal = (carrier: { name: string; phone?: string; email?: string; price?: number }) => {
    if (onSendEmailProposal) {
      onSendEmailProposal(order, carrier);
      return;
    }
    const subject = `Коммерческое предложение по рейсу ${order.route_from} ➔ ${order.route_to} (${order.order_number})`;
    const body = `Здравствуйте, ${carrier.name || 'Партнер'}!\n\nНаправляем коммерческое предложение по перевозке:\nМаршрут: ${order.route_from} ➔ ${order.route_to}\nГруз: ${order.cargo_info || 'Груз'}\nСтавка: ${carrier.price && carrier.price > 0 ? `${carrier.price.toLocaleString()} ₽` : 'По согласованию'}\nНомер заявки: ${order.order_number}\n\nС уважением,\nЛогистический отдел`;
    const mailto = `mailto:${carrier.email || ''}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
    window.open(mailto, '_blank');
    onNotify?.('info', 'Почта', `Сформировано КП для ${carrier.name || 'перевозчика'}`);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs animate-in fade-in duration-200">
      <div className="relative w-full max-w-2xl bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-2xl overflow-hidden flex flex-col max-h-[85vh]">
        {/* Заголовок */}
        <div className="px-5 py-4 border-b border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between bg-[#F4F5F6] dark:bg-[#16181B]">
          <div>
            <div className="flex items-center gap-2">
              <h3 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF]">
                Отклики перевозчиков
              </h3>
              <span className="px-2 py-0.5 rounded text-[10px] font-mono font-medium bg-amber-500/10 text-[#D97706] dark:text-[#F59E0B] border border-amber-500/20">
                Заявка #{order.order_number}
              </span>
            </div>
            <p className="text-xs text-[#5A606D] dark:text-[#9DA4B0] mt-0.5">
              Маршрут: <b>{order.route_from} ➔ {order.route_to}</b> • Наша ставка: <b>{order.rate_nonds?.toLocaleString() || order.rate_nds?.toLocaleString()} ₽</b>
            </p>
          </div>
          <button
            onClick={onClose}
            className="p-1.5 rounded-lg text-[#88909E] hover:text-[#181A1F] dark:text-[#636B78] dark:hover:text-[#EAECEF] hover:bg-[#E5E7EB] dark:hover:bg-[#2E333D] transition-colors"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Табы */}
        <div className="flex border-b border-[#E5E7EB] dark:border-[#2E333D] bg-[#F4F5F6]/70 dark:bg-[#16181B]/70 px-5 pt-2">
          <button
            type="button"
            onClick={() => setActiveTab('responses')}
            className={`pb-2.5 px-3 text-xs font-bold transition-all relative flex items-center gap-1.5 cursor-pointer ${
              activeTab === 'responses'
                ? 'text-[#D97706] dark:text-[#F59E0B] border-b-2 border-[#D97706]'
                : 'text-[#5A606D] dark:text-[#9DA4B0] hover:text-[#181A1F] dark:hover:text-[#EAECEF]'
            }`}
          >
            <UserCheck className="w-3.5 h-3.5" />
            <span>Прямые отклики</span>
            <span className="ml-1 px-1.5 py-0.2 rounded-full text-[10px] bg-[#E5E7EB] dark:bg-[#2E333D] text-[#5A606D] dark:text-[#9DA4B0]">
              {responses.length}
            </span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('offers')}
            className={`pb-2.5 px-3 text-xs font-bold transition-all relative flex items-center gap-1.5 cursor-pointer ${
              activeTab === 'offers'
                ? 'text-[#D97706] dark:text-[#F59E0B] border-b-2 border-[#D97706]'
                : 'text-[#5A606D] dark:text-[#9DA4B0] hover:text-[#181A1F] dark:hover:text-[#EAECEF]'
            }`}
          >
            <TrendingDown className="w-3.5 h-3.5" />
            <span>Встречные торги</span>
            <span className="ml-1 px-1.5 py-0.2 rounded-full text-[10px] bg-[#E5E7EB] dark:bg-[#2E333D] text-[#5A606D] dark:text-[#9DA4B0]">
              {offers.length}
            </span>
          </button>
        </div>

        {/* Список откликов */}
        <div className="p-5 overflow-y-auto space-y-3 flex-1 text-[13px]">
          {loading ? (
            <div className="py-12 flex flex-col items-center justify-center text-[#5A606D] dark:text-[#9DA4B0] gap-2">
              <div className="w-6 h-6 border-2 border-[#D97706] border-t-transparent rounded-full animate-spin" />
              <span className="text-xs">Загрузка откликов с биржи ATI.SU...</span>
            </div>
          ) : activeTab === 'responses' ? (
            responses.length === 0 ? (
              <EmptyState
                icon={<UserCheck className="w-10 h-10 text-amber-500/40" />}
                title="Прямых откликов пока нет"
                description="Когда перевозчики на бирже ATI.SU нажмут «Откликнуться», их контакты и ставки появятся здесь."
              />
            ) : (
              responses.map((resp) => {
                const price = resp.price_no_nds || resp.price_nds || 0;
                return (
                  <div
                    key={resp.response_id}
                    className="p-4 rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#1C1F24] hover:border-[#D97706] transition-all space-y-2.5 shadow-xs"
                  >
                    <div className="flex items-start justify-between">
                      <div>
                        <div className="flex items-center gap-2">
                          <span className="font-bold text-[#181A1F] dark:text-[#EAECEF] text-sm">
                            {resp.carrier_name || 'Перевозчик'}
                          </span>
                          {resp.carrier_inn && (
                            <span className="text-[11px] text-[#5A606D] font-mono">
                              ИНН: {resp.carrier_inn}
                            </span>
                          )}
                        </div>
                        {resp.comment && (
                          <p className="text-xs text-[#5A606D] dark:text-[#9DA4B0] mt-1 italic bg-[#F4F5F6] dark:bg-[#16181B] p-2 rounded border border-[#E5E7EB] dark:border-[#2E333D]">
                            «{resp.comment}»
                          </p>
                        )}
                      </div>

                      <div className="text-right">
                        <div className="text-base font-bold font-mono text-[#D97706] dark:text-[#F59E0B]">
                          {price > 0 ? `${price.toLocaleString()} ₽` : 'По согласованию'}
                        </div>
                        <div className="text-[10px] text-[#88909E] dark:text-[#636B78]">
                          {resp.price_nds > 0 ? 'с НДС' : 'без НДС'}
                        </div>
                      </div>
                    </div>

                    {/* Кнопки коммуникации */}
                    <div className="pt-2 border-t border-[#E2E8F0] dark:border-[#2A303C] flex items-center justify-between">
                      <div className="text-[11px] text-[#64748B] dark:text-[#94A3B8] flex items-center gap-1">
                        <Clock className="w-3 h-3" />
                        <span>
                          {resp.created_at ? new Date(resp.created_at).toLocaleString('ru-RU') : 'Недавно'}
                        </span>
                      </div>

                      <div className="flex items-center gap-2">
                        {/* Звонок */}
                        {resp.carrier_phone && (
                          <a
                            href={`tel:${resp.carrier_phone}`}
                            className="px-2.5 py-1 rounded-md bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 text-xs font-semibold flex items-center gap-1 border border-emerald-500/30 transition-colors"
                          >
                            <Phone className="w-3 h-3" />
                            <span>{resp.carrier_phone}</span>
                          </a>
                        )}

                        {/* WhatsApp */}
                        {resp.carrier_phone && (
                          <a
                            href={getWhatsAppLink(resp.carrier_name, resp.carrier_phone, price)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="px-2.5 py-1 rounded-md bg-emerald-500/10 hover:bg-emerald-500/20 text-[#128C7E] dark:text-[#25D366] text-xs font-semibold flex items-center gap-1 border border-emerald-500/30 transition-colors"
                          >
                            <MessageCircle className="w-3 h-3" />
                            <span>WhatsApp</span>
                          </a>
                        )}

                        {/* Отправить КП */}
                        <button
                          type="button"
                          onClick={() =>
                            handleEmailProposal({
                              name: resp.carrier_name,
                              phone: resp.carrier_phone,
                              email: resp.carrier_email,
                              price,
                            })
                          }
                          className="px-2.5 py-1 rounded-md bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] hover:border-[#D97706] text-[#181A1F] dark:text-[#EAECEF] text-xs font-medium flex items-center gap-1 transition-colors cursor-pointer"
                        >
                          <Mail className="w-3 h-3 text-[#D97706]" />
                          <span>Email КП</span>
                        </button>
                      </div>
                    </div>
                  </div>
                );
              })
            )
          ) : offers.length === 0 ? (
            <EmptyState
              icon={<TrendingDown className="w-10 h-10 text-amber-500/40" />}
              title="Встречных предложений по цене нет"
              description="Если включен торг, встречные предложения перевозчиков по ставке отобразятся в этом разделе."
            />
          ) : (
            offers.map((off) => (
              <div
                key={off.offer_id}
                className="p-4 rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#1C1F24] hover:border-[#D97706] transition-all space-y-2 shadow-xs"
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="font-bold text-[#181A1F] dark:text-[#EAECEF] text-sm">
                      {off.carrier_name || 'Перевозчик'}
                    </span>
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase ${
                        off.state === 'accepted'
                          ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20'
                          : off.state === 'rejected'
                          ? 'bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20'
                          : 'bg-amber-500/10 text-[#D97706] dark:text-[#F59E0B] border border-amber-500/20'
                      }`}
                    >
                      {off.state === 'active' ? 'В торгах' : off.state}
                    </span>
                  </div>

                  <div className="text-right">
                    <div className="text-base font-bold font-mono text-[#D97706] dark:text-[#F59E0B]">
                      {off.price.toLocaleString()} ₽
                    </div>
                  </div>
                </div>

                <div className="pt-2 border-t border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between text-xs text-[#5A606D] dark:text-[#9DA4B0]">
                  <span>
                    Предложение: {off.created_at ? new Date(off.created_at).toLocaleDateString() : 'Сегодня'}
                  </span>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() =>
                        handleEmailProposal({
                          name: off.carrier_name,
                          price: off.price,
                        })
                      }
                      className="px-2.5 py-1 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] hover:border-[#D97706] text-xs flex items-center gap-1 cursor-pointer transition-colors text-[#181A1F] dark:text-[#EAECEF]"
                    >
                      <Mail className="w-3 h-3 text-[#D97706]" />
                      <span>Направить КП</span>
                    </button>
                  </div>
                </div>
              </div>
            ))
          )}
        </div>

        {/* Футер */}
        <div className="px-5 py-3 border-t border-[#E5E7EB] dark:border-[#2E333D] bg-[#F4F5F6] dark:bg-[#16181B] flex items-center justify-between">
          <div className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
            Синхронизация с биржей в реальном времени через фоновый радар
          </div>
          <button
            type="button"
            onClick={onClose}
            className="px-4 py-2 text-xs font-semibold rounded-lg bg-[#E5E7EB] dark:bg-[#2E333D] text-[#181A1F] dark:text-[#EAECEF] hover:bg-[#CBD0D8] dark:hover:bg-[#3F4552] transition-colors cursor-pointer"
          >
            Закрыть
          </button>
        </div>
      </div>
    </div>
  );
};
