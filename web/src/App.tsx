import React, { useState, useEffect, useCallback } from 'react';
import { api } from './lib/api';
import type { User, ATIOrder, DocumentItem, Driver, Vehicle, GenerateDocResponse, RadarStatus } from './types';
import { Sidebar, type NavTab } from './components/layout/Sidebar';
import { Header } from './components/layout/Header';
import { OrdersFeed } from './components/orders/OrdersFeed';
import { OrderDetailsSheet } from './components/orders/OrderDetailsSheet';
import { DocumentsJournal } from './components/documents/DocumentsJournal';
import { DriversView } from './components/drivers/DriversView';
import { GenerateDocModal } from './components/wizard/GenerateDocModal';
import { LoginView } from './components/auth/LoginView';
import { SettingsView } from './components/settings/SettingsView';
import { CargoOwnersView } from './components/desk/CargoOwnersView';
import { FirmRadarView } from './components/desk/FirmRadarView';
import { GoldenTenView } from './components/desk/GoldenTenView';
import { StealthBlacklistView } from './components/desk/StealthBlacklistView';
import { CloneLoadModal } from './components/orders/CloneLoadModal';
import { CarrierResponsesModal } from './components/orders/CarrierResponsesModal';
import { EmployeesView } from './components/employees/EmployeesView';
import { ShieldAlert, CheckCircle, Info, X } from 'lucide-react';

export const App: React.FC = () => {
  const [user, setUser] = useState<User | null>(null);
  const [authChecking, setAuthChecking] = useState<boolean>(true);

  const [activeTab, setActiveTab] = useState<NavTab>('orders');
  const [orders, setOrders] = useState<ATIOrder[]>([]);
  const [documents, setDocuments] = useState<DocumentItem[]>([]);
  const [drivers, setDrivers] = useState<Driver[]>([]);
  const [vehicles, setVehicles] = useState<Vehicle[]>([]);

  const [searchQuery, setSearchQuery] = useState<string>('');
  const [selectedOrderForSheet, setSelectedOrderForSheet] = useState<ATIOrder | null>(null);
  const [selectedOrderForDoc, setSelectedOrderForDoc] = useState<ATIOrder | null>(null);
  const [isGenerateModalOpen, setIsGenerateModalOpen] = useState<boolean>(false);
  const [cloneModalOrder, setCloneModalOrder] = useState<ATIOrder | null>(null);
  const [isCloneModalOpen, setIsCloneModalOpen] = useState<boolean>(false);
  const [responsesModalOrder, setResponsesModalOrder] = useState<ATIOrder | null>(null);
  const [isResponsesModalOpen, setIsResponsesModalOpen] = useState<boolean>(false);

  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [radarStatus, setRadarStatus] = useState<RadarStatus | null>(null);
  const [isExpanded, setIsExpanded] = useState<boolean>(true);
  const [isDark, setIsDark] = useState<boolean>(() => {
    const saved = localStorage.getItem('theme');
    if (saved) return saved === 'dark';
    return typeof window !== 'undefined' && window.matchMedia('(prefers-color-scheme: dark)').matches;
  });

  const [notification, setNotification] = useState<{ type: 'success' | 'error' | 'info'; text: string } | null>(null);

  // Синхронизация класса dark на корневом элементе
  useEffect(() => {
    if (isDark) {
      document.documentElement.classList.add('dark');
      localStorage.setItem('theme', 'dark');
    } else {
      document.documentElement.classList.remove('dark');
      localStorage.setItem('theme', 'light');
    }
  }, [isDark]);

  // Слушатель завершения сессии (Single Active Session)
  useEffect(() => {
    const handleSessionTerminated = () => {
      setUser(null);
      setNotification({
        type: 'error',
        text: 'Выполнен вход с другого устройства. Текущая сессия завершена.',
      });
    };
    window.addEventListener('session_terminated', handleSessionTerminated);
    return () => window.removeEventListener('session_terminated', handleSessionTerminated);
  }, []);

  // Автоматическое скрытие плавающего уведомления через 4 секунды
  useEffect(() => {
    if (notification) {
      const timer = setTimeout(() => {
        setNotification(null);
      }, 4000);
      return () => clearTimeout(timer);
    }
  }, [notification]);

  // Первичная проверка токена
  useEffect(() => {
    const checkAuth = async () => {
      const token = api.getToken();
      if (!token) {
        setAuthChecking(false);
        return;
      }
      try {
        const me = await api.getMe();
        setUser(me);
      } catch {
        api.setToken(null);
      } finally {
        setAuthChecking(false);
      }
    };
    checkAuth();
  }, []);

  // Загрузка рабочих данных
  const loadData = useCallback(async () => {
    if (!user) return;
    setIsLoading(true);
    try {
      const [fetchedOrders, fetchedDocs, fetchedDrivers, fetchedVehicles] = await Promise.all([
        api.getOrders().catch(() => []),
        api.getDocuments().catch(() => ({ documents: [], total: 0 })),
        api.getDrivers().catch(() => []),
        api.getVehicles().catch(() => []),
      ]);
      setOrders(fetchedOrders);
      setDocuments(fetchedDocs.documents || []);
      setDrivers(fetchedDrivers);
      setVehicles(fetchedVehicles);
    } catch (err: any) {
      console.error('Failed to load dashboard data:', err);
    } finally {
      setIsLoading(false);
    }
  }, [user]);

  const fetchRadarStatus = useCallback(async () => {
    if (!user) return;
    try {
      const status = await api.getRadarStatus();
      setRadarStatus(status);
    } catch {
      // Игнорируем фоновые ошибки
    }
  }, [user]);

  useEffect(() => {
    if (user) {
      const timer = setTimeout(() => {
        void loadData();
        void fetchRadarStatus();
      }, 0);
      return () => clearTimeout(timer);
    }
  }, [user, loadData, fetchRadarStatus]);

  // Опрос радара ATI.SU
  const handlePollRadar = async () => {
    try {
      const res = await api.pollRadarManual();
      setNotification({
        type: 'success',
        text: res.message || `Радар АТИ опрошен: новых заявок: ${res.new_orders_count}, обновлено: ${res.updated_orders_count}`,
      });
    } catch (err: any) {
      setNotification({ type: 'error', text: err.message || 'Ошибка опроса радара' });
    } finally {
      // Всегда обновляем данные, чтобы любые сохраненные грузы немедленно отобразились
      await loadData();
      await fetchRadarStatus();
    }
  };

  // Переключение автоопроса ATI.SU (ВКЛ / ВЫКЛ)
  const handleTogglePolling = async () => {
    try {
      const res = await api.toggleRadarPolling();
      setNotification({
        type: 'info',
        text: res.message || (res.polling_enabled ? 'Автоопрос ATI включен' : 'Автоопрос ATI отключен (пауза)'),
      });
      await fetchRadarStatus();
    } catch (err: any) {
      setNotification({
        type: 'error',
        text: err.message || 'Ошибка переключения автоопроса ATI',
      });
    }
  };

  // Стелс-клонирование груза (открытие диалога параметров клона)
  const handleStealthClone = (order: ATIOrder) => {
    setCloneModalOrder(order);
    setIsCloneModalOpen(true);
  };

  const handleCloneSuccess = async (clonedOrder: ATIOrder, marginRub: number, marginPct: number) => {
    setNotification({
      type: 'success',
      text: `Рейс ${clonedOrder.order_number || ''} скопирован в скрытый список АТИ с маржой +${marginRub.toLocaleString('ru-RU')} ₽ (${marginPct}%)!`,
    });
    setIsCloneModalOpen(false);
    setCloneModalOrder(null);
    await loadData();
  };

  // Просмотр откликов перевозчиков
  const handleOpenResponses = (order: ATIOrder) => {
    setResponsesModalOrder(order);
    setIsResponsesModalOpen(true);
  };

  // Открытие модалки формирования договора
  const handleOpenGenerateDoc = (order?: ATIOrder) => {
    setSelectedOrderForDoc(order || null);
    setIsGenerateModalOpen(true);
  };

  const handleDocumentCreated = async (resp: GenerateDocResponse) => {
    setNotification({
      type: 'success',
      text: `Договор № ${resp.document.doc_number} сформирован! Наложены печать и факсимиле.`,
    });
    await loadData();
  };

  if (authChecking) {
    return (
      <div className="min-h-screen bg-[#F4F5F6] dark:bg-[#16181B] flex items-center justify-center text-xs text-[#5A606D]">
        Инициализация защищенной сессии DocLogista...
      </div>
    );
  }

  if (!user) {
    return (
      <>
        {notification && (
          <div className="fixed top-4 right-4 z-50 p-3 rounded bg-[#FEE2E2] dark:bg-[#450A0A] text-[#DC2626] border border-[#FCA5A5] text-xs shadow-lg max-w-md flex items-center gap-2">
            <ShieldAlert className="w-4 h-4 shrink-0" />
            <span>{notification.text}</span>
          </div>
        )}
        <LoginView onLoginSuccess={(u) => setUser(u)} />
      </>
    );
  }

  const getActiveTabTitle = () => {
    switch (activeTab) {
      case 'orders':
        return { title: 'Мои грузы и лента', subtitle: '' };
      case 'employees':
        return { title: 'Штат сотрудников', subtitle: '' };
      case 'owners':
        return { title: 'База заказчиков', subtitle: '' };
      case 'radar':
        return { title: 'Разведка фирм ATI.SU', subtitle: '' };
      case 'golden_ten':
        return { title: '«Золотая десятка»', subtitle: '' };
      case 'stealth':
        return { title: 'Черный список', subtitle: '' };
      case 'documents':
        return { title: 'Журнал договоров', subtitle: '' };
      case 'drivers':
        return { title: 'Автопарк', subtitle: '' };
      case 'settings':
        return { title: 'Настройки', subtitle: '' };
      default:
        return { title: 'Золотая десятка', subtitle: '' };
    }
  };

  const { title, subtitle } = getActiveTabTitle();

  return (
    <div className="flex h-screen bg-[#F4F5F6] dark:bg-[#16181B] overflow-hidden text-[#181A1F] dark:text-[#EAECEF]">
      {/* Узкий эргономичный сайдбар */}
      <Sidebar
        activeTab={activeTab}
        setActiveTab={setActiveTab}
        user={user}
        onLogout={() => {
          api.logout();
          setUser(null);
        }}
        isDark={isDark}
        setIsDark={setIsDark}
        isExpanded={isExpanded}
        setIsExpanded={setIsExpanded}
        radarStatus={radarStatus}
      />

      {/* Основная рабочая область */}
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        {/* Шапка с поиском и кнопкой радара */}
        <Header
          title={title}
          subtitle={subtitle}
          searchQuery={searchQuery}
          setSearchQuery={setSearchQuery}
          onPollRadar={handlePollRadar}
          onTogglePolling={handleTogglePolling}
          onOpenGenerateDoc={activeTab === 'orders' || activeTab === 'documents' ? () => handleOpenGenerateDoc() : undefined}
          radarStatus={radarStatus}
          showSearch={activeTab === 'orders' || activeTab === 'documents'}
        />

        {/* Всплывающее уведомление (Плавающий Toast без сдвига верстки) */}
        {notification && (
          <div
            className={`fixed bottom-6 right-6 z-50 p-3 rounded-lg text-xs flex items-center justify-between border shadow-lg max-w-md transition-all ${
              notification.type === 'success'
                ? 'bg-[#DCFCE7] dark:bg-[#052E16] text-[#15803D] dark:text-[#22C55E] border-[#86EFAC] dark:border-[#14532D]'
                : notification.type === 'error'
                ? 'bg-[#FEE2E2] dark:bg-[#450A0A] text-[#DC2626] dark:text-[#EF4444] border-[#FCA5A5] dark:border-[#7F1D1D]'
                : 'bg-[#FEF3C7] dark:bg-[#451A03] text-[#D97706] dark:text-[#F59E0B] border-[#FDE68A] dark:border-[#78350F]'
            }`}
          >
            <div className="flex items-center gap-2">
              {notification.type === 'success' ? (
                <CheckCircle className="w-4 h-4 shrink-0" />
              ) : (
                <Info className="w-4 h-4 shrink-0" />
              )}
              <span>{notification.text}</span>
            </div>
            <button
              onClick={() => setNotification(null)}
              className="text-xs font-mono font-bold hover:opacity-75 cursor-pointer ml-3 p-0.5 rounded"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          </div>
        )}

        {/* Рабочий экран текущей вкладки */}
        <main className="flex-1 p-6 overflow-hidden">
          {activeTab === 'orders' && (
            <OrdersFeed
              orders={orders}
              drivers={drivers}
              vehicles={vehicles}
              searchQuery={searchQuery}
              onSearchChange={setSearchQuery}
              onSelectOrder={(ord) => setSelectedOrderForSheet(ord)}
              onGenerateDoc={(ord) => handleOpenGenerateDoc(ord)}
              onStealthClone={handleStealthClone}
              onViewResponses={handleOpenResponses}
              isLoading={isLoading}
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'employees' && (
            <EmployeesView
              orders={orders}
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'owners' && (
            <CargoOwnersView
              onCloneLoad={handleStealthClone}
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'radar' && (
            <FirmRadarView
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'golden_ten' && (
            <GoldenTenView
              onCloneLoad={handleStealthClone}
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'stealth' && (
            <StealthBlacklistView
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'documents' && (
            <DocumentsJournal
              documents={documents}
              searchQuery={searchQuery}
              isLoading={isLoading}
            />
          )}

          {activeTab === 'drivers' && (
            <DriversView
              drivers={drivers}
              vehicles={vehicles}
              onRefresh={loadData}
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}

          {activeTab === 'settings' && (
            <SettingsView
              onNotify={(type, text) => setNotification({ type, text })}
            />
          )}
        </main>
      </div>

      {/* Выдвижная шторка деталей заявки справа (Sheet) */}
      <OrderDetailsSheet
        order={selectedOrderForSheet}
        onClose={() => setSelectedOrderForSheet(null)}
        onGenerateDoc={(ord) => {
          setSelectedOrderForSheet(null);
          handleOpenGenerateDoc(ord);
        }}
        onStealthClone={(ord) => {
          handleStealthClone(ord);
        }}
        onViewResponses={(ord) => {
          handleOpenResponses(ord);
        }}
        drivers={drivers}
        vehicles={vehicles}
      />

      {/* Модалка формирования договора */}
      <GenerateDocModal
        isOpen={isGenerateModalOpen}
        onClose={() => {
          setIsGenerateModalOpen(false);
          setSelectedOrderForDoc(null);
        }}
        preselectedOrder={selectedOrderForDoc}
        drivers={drivers}
        vehicles={vehicles}
        onDocumentCreated={handleDocumentCreated}
      />

      {/* Модалка клонирования груза со стелс-маржой (-13%, кузова, даты) */}
      <CloneLoadModal
        order={cloneModalOrder}
        isOpen={isCloneModalOpen}
        onClose={() => {
          setIsCloneModalOpen(false);
          setCloneModalOrder(null);
        }}
        onSuccess={handleCloneSuccess}
        onNotify={(type, title, message) => {
          setNotification({
            type: type === 'warning' ? 'info' : type,
            text: `${title}: ${message}`,
          });
        }}
      />

      {/* Модалка откликов и встречных предложений перевозчиков (Звонок/WA/КП) */}
      <CarrierResponsesModal
        order={responsesModalOrder}
        isOpen={isResponsesModalOpen}
        onClose={() => {
          setIsResponsesModalOpen(false);
          setResponsesModalOrder(null);
        }}
        onNotify={(type, title, message) => {
          setNotification({
            type: type === 'warning' ? 'info' : type,
            text: `${title}: ${message}`,
          });
        }}
        onSendEmailProposal={(ord, carrier) => {
          const subject = `Коммерческое предложение по рейсу ${ord.route_from} ➔ ${ord.route_to} (${ord.order_number})`;
          const body = `Здравствуйте, ${carrier.name || 'Партнер'}!\n\nПредлагаем сотрудничество по перевозке груза:\nМаршрут: ${ord.route_from} ➔ ${ord.route_to}\nГруз: ${ord.cargo_info || 'Груз'}\nСтавка: ${carrier.price && carrier.price > 0 ? `${carrier.price.toLocaleString()} ₽` : 'По согласованию'}\nНомер заявки: ${ord.order_number}\n\nС уважением,\nЛогистический отдел`;
          const mailto = `mailto:${carrier.email || ''}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
          window.open(mailto, '_blank');
          setNotification({
            type: 'info',
            text: `Подготовлено КП для ${carrier.name}`,
          });
        }}
      />
    </div>
  );
};

export default App;
