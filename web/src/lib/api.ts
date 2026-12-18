import type {
  User,
  Company,
  SettingsResponse,
  ATIOrder,
  DocumentItem,
  Driver,
  Vehicle,
  GenerateDocRequest,
  GenerateDocResponse,
  RadarStatus,
  ATIResponse,
  CounterOffer,
  CitySearchResult,
  StealthClonePayload,
  DailyQuotaStatus,
  ManagerConfig,
} from '../types';
import { logger } from './logger';

const API_BASE = '/api/v1';

class ApiClient {
  private token: string | null = null;

  constructor() {
    this.token = localStorage.getItem('doclogista_token');
  }

  setToken(token: string | null) {
    this.token = token;
    if (token) {
      localStorage.setItem('doclogista_token', token);
    } else {
      localStorage.removeItem('doclogista_token');
    }
  }

  getToken(): string | null {
    return this.token;
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const headers: Record<string, string> = {
      ...(options.headers as Record<string, string>),
    };

    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`;
    }

    if (!(options.body instanceof FormData) && !headers['Content-Type']) {
      headers['Content-Type'] = 'application/json';
    }

    let response: Response;
    try {
      response = await fetch(`${API_BASE}${endpoint}`, {
        ...options,
        headers,
      });
    } catch (netErr: any) {
      const isFailedToFetch = netErr.name === 'TypeError' || netErr.message?.includes('fetch');
      const errDetail = isFailedToFetch
        ? `Сервер Core API не отвечает или разорвал соединение (таймаут). Проверьте работу службы в logs/backend.log.`
        : (netErr.message || 'Сетевая ошибка запроса');
      logger.error('API:Network', `${options.method || 'GET'} ${endpoint} failed: ${netErr.message}`, {
        endpoint,
        error: netErr.message,
      });
      throw new Error(errDetail);
    }

    if (response.status === 401) {
      const errorData = await response.json().catch(() => ({}));
      if (errorData.error === 'session_terminated') {
        this.setToken(null);
        window.dispatchEvent(new CustomEvent('session_terminated'));
      }
      logger.warn('API:Auth', `Unauthorized on ${endpoint}: ${errorData.message || 'Session expired'}`);
      throw new Error(errorData.message || 'Сессия завершена или токен недействителен');
    }

    if (!response.ok) {
      const err = await response.json().catch(() => ({ message: response.statusText }));
      const msg = err.message || err.error || `HTTP ${response.status}`;
      logger.warn('API:HttpError', `${options.method || 'GET'} ${endpoint} returned ${response.status}: ${msg}`);
      throw new Error(msg);
    }

    return response.json();
  }

  // --- Auth ---
  async login(email: string, password: string): Promise<{ token: string; user: User }> {
    const res = await this.request<{ token: string; user: User }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
    this.setToken(res.token);
    return res;
  }

  async register(data: { company_name: string; inn: string; email: string; password: string; full_name?: string }): Promise<{ token: string; user: User }> {
    const res = await this.request<{ token: string; user: User }>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(data),
    });
    this.setToken(res.token);
    return res;
  }

  async getMe(): Promise<User> {
    return this.request<User>('/auth/me');
  }

  async logout(): Promise<void> {
    try {
      await this.request('/auth/logout', { method: 'POST' });
    } finally {
      this.setToken(null);
    }
  }

  // --- Orders ---
  async getOrders(): Promise<ATIOrder[]> {
    return this.request<ATIOrder[]>('/orders');
  }

  async getOrder(id: string): Promise<ATIOrder> {
    return this.request<ATIOrder>(`/orders/${id}`);
  }

  async assignDriverToOrder(orderId: string, data: { driver_id: string; tractor_id?: string; trailer_id?: string }): Promise<ATIOrder> {
    return this.request<ATIOrder>(`/orders/${orderId}/assign`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async stealthClone(payload: StealthClonePayload | { donor_order_id: string; margin_rub: number }): Promise<{
    success: boolean;
    order: ATIOrder;
    cloned_load_id: string;
    donor_load_id: string;
    margin_rub: number;
    margin_percent: number;
  }> {
    return this.request('/ati/clone', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  }

  async getLoadResponses(loadId: string): Promise<{ success: boolean; load_id: string; count: number; responses: ATIResponse[] }> {
    return this.request(`/ati/loads/${loadId}/responses`);
  }

  async getLoadCounterOffers(loadId: string): Promise<{ success: boolean; load_id: string; count: number; offers: CounterOffer[] }> {
    return this.request(`/ati/loads/${loadId}/counter-offers`);
  }

  async lookupCities(query: string, limit: number = 20): Promise<{ success: boolean; query: string; count: number; cities: CitySearchResult[] }> {
    return this.request(`/ati/cities/lookup?q=${encodeURIComponent(query)}&limit=${limit}`);
  }

  async getRadarStatus(): Promise<RadarStatus> {
    return this.request<RadarStatus>('/ati/radar/status');
  }

  async pollRadarManual(): Promise<{ success: boolean; new_orders_count: number; updated_orders_count: number; total_loads?: number; message?: string }> {
    return this.request('/ati/radar/poll', { method: 'POST' });
  }

  // --- Documents ---
  async getDocuments(): Promise<{ documents: DocumentItem[]; total: number }> {
    return this.request<{ documents: DocumentItem[]; total: number }>('/documents');
  }

  async getDocument(id: string): Promise<DocumentItem> {
    return this.request<DocumentItem>(`/documents/${id}`);
  }

  async generateDocument(req: GenerateDocRequest): Promise<GenerateDocResponse> {
    return this.request<GenerateDocResponse>('/documents/generate', {
      method: 'POST',
      body: JSON.stringify(req),
    });
  }

  async downloadDocument(docId: string, format: 'pdf' | 'docx', filename?: string): Promise<void> {
    const url = `${API_BASE}/documents/${docId}/download?format=${format}`;
    const headers: Record<string, string> = {};
    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`;
    }
    const response = await fetch(url, { headers });
    if (!response.ok) {
      const err = await response.json().catch(() => ({ message: response.statusText }));
      throw new Error(err.message || 'Ошибка скачивания файла');
    }
    const blob = await response.blob();
    const downloadUrl = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = downloadUrl;
    a.download = filename || `document_${docId}.${format}`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    setTimeout(() => window.URL.revokeObjectURL(downloadUrl), 1500);
  }

  async getDocumentBlobUrl(docId: string, format: 'pdf' | 'docx' = 'pdf'): Promise<string> {
    const url = `${API_BASE}/documents/${docId}/download?format=${format}`;
    const headers: Record<string, string> = {};
    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`;
    }
    const response = await fetch(url, { headers });
    if (!response.ok) {
      throw new Error('Не удалось загрузить документ для предпросмотра');
    }
    const blob = await response.blob();
    return window.URL.createObjectURL(blob);
  }

  // --- Drivers & Vehicles ---
  async getDrivers(): Promise<Driver[]> {
    return this.request<Driver[]>('/drivers');
  }

  async createDriver(data: {
    full_name: string;
    phone?: string;
    license_number?: string;
    status?: string;
    passport_pii?: {
      series_number?: string;
      issue_date?: string;
      division_code?: string;
      registration?: string;
    };
  }): Promise<Driver> {
    return this.request<Driver>('/drivers', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async getDriver(id: string): Promise<{ driver: Driver; passport_pii?: any }> {
    return this.request<{ driver: Driver; passport_pii?: any }>(`/drivers/${id}`);
  }

  async updateDriver(
    id: string,
    data: {
      full_name?: string;
      phone?: string;
      license_number?: string;
      passport_series_num?: string;
      status?: string;
      rating?: number;
      passport_pii?: {
        series_number?: string;
        issue_date?: string;
        division_code?: string;
        registration?: string;
      };
    }
  ): Promise<Driver> {
    return this.request<Driver>(`/drivers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteDriver(id: string): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>(`/drivers/${id}`, { method: 'DELETE' });
  }

  async getVehicles(): Promise<Vehicle[]> {
    return this.request<Vehicle[]>('/vehicles');
  }

  async getVehicle(id: string): Promise<Vehicle> {
    return this.request<Vehicle>(`/vehicles/${id}`);
  }

  async createVehicle(data: {
    type: 'tractor' | 'trailer';
    make_model: string;
    plate_number: string;
    sts_number?: string;
    capacity_ton?: number;
    volume_m3?: number;
  }): Promise<Vehicle> {
    return this.request<Vehicle>('/vehicles', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateVehicle(
    id: string,
    data: {
      type?: 'tractor' | 'trailer';
      make_model?: string;
      plate_number?: string;
      sts_number?: string;
      capacity_ton?: number;
      volume_m3?: number;
    }
  ): Promise<Vehicle> {
    return this.request<Vehicle>(`/vehicles/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteVehicle(id: string): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>(`/vehicles/${id}`, { method: 'DELETE' });
  }

  // --- Settings & Account ---
  async getSettings(): Promise<SettingsResponse> {
    return this.request<SettingsResponse>('/settings');
  }

  async updateCompany(data: Partial<Company>): Promise<{ success: boolean; company: Company }> {
    return this.request<{ success: boolean; company: Company }>('/settings/company', {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async updateATI(data: { ati_id: string; token?: string; stealth_list_id: string; polling_enabled: boolean }): Promise<any> {
    return this.request<any>('/settings/ati', {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async updateProfile(data: { full_name: string; email: string; new_password?: string }): Promise<any> {
    return this.request<any>('/settings/profile', {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async uploadStamp(file: File): Promise<{ success: boolean; category: string; original_name: string; file_id: string }> {
    const formData = new FormData();
    formData.append('file', file);
    return this.request<{ success: boolean; category: string; original_name: string; file_id: string }>('/settings/stamp', {
      method: 'POST',
      body: formData,
    });
  }

  async uploadSignature(file: File): Promise<{ success: boolean; category: string; original_name: string; file_id: string }> {
    const formData = new FormData();
    formData.append('file', file);
    return this.request<{ success: boolean; category: string; original_name: string; file_id: string }>('/settings/signature', {
      method: 'POST',
      body: formData,
    });
  }

  async deleteFacsimile(type: 'stamp' | 'signature'): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>(`/settings/facsimile/${type}`, {
      method: 'DELETE',
    });
  }

  getFacsimileUrl(type: 'stamp' | 'signature'): string {
    const token = this.getToken();
    return `${API_BASE}/settings/facsimile/${type}${token ? `?token=${encodeURIComponent(token)}` : ''}`;
  }


  // ==========================================
  // DESKLOGISTA: МЕТОДЫ ЭКСПЕДИТОРСКОГО ТЕРМИНАЛА
  // ==========================================

  // --- Разведка фирм ATI.SU ---
  async lookupDeskFirm(query: string): Promise<{ success: boolean; firm: any }> {
    return this.request<{ success: boolean; firm: any }>(`/desk/firms/lookup?q=${encodeURIComponent(query)}`);
  }

  // --- Заказчики / База грузовладельцев ---
  async getDeskOwners(): Promise<{ success: boolean; owners: any[]; total: number; tracked_count: number }> {
    return this.request('/desk/owners');
  }

  async saveDeskOwner(owner: any): Promise<{ success: boolean; message: string; ati_id: string }> {
    return this.request('/desk/owners', {
      method: 'POST',
      body: JSON.stringify(owner),
    });
  }

  async deleteDeskOwner(atiId: string): Promise<{ success: boolean; message: string }> {
    return this.request(`/desk/owners/${atiId}`, { method: 'DELETE' });
  }

  async toggleDeskOwnerTracking(atiId: string, isTracked: boolean): Promise<{ success: boolean; is_tracked: boolean }> {
    return this.request(`/desk/owners/${atiId}/tracking`, {
      method: 'PUT',
      body: JSON.stringify({ is_tracked: isTracked }),
    });
  }

  async compareDeskOwner(atiId: string): Promise<any> {
    return this.request(`/desk/owners/${atiId}/compare`, { method: 'POST' });
  }

  // --- Радар событий грузовладельцев ---
  async getDeskRadarEvents(limit: number = 60): Promise<{ success: boolean; events: any[]; total: number }> {
    return this.request(`/desk/radar/events?limit=${limit}`);
  }

  async pollDeskRadar(): Promise<{ success: boolean; message: string; tracked_firms: number }> {
    return this.request('/desk/radar/poll', { method: 'POST' });
  }

  async clearDeskRadarEvents(): Promise<{ success: boolean; message: string }> {
    return this.request('/desk/radar/events', { method: 'DELETE' });
  }

  // --- Экспедиторские связки (Наш груз ➔ Донор) ---
  async getDeskLinks(): Promise<{ success: boolean; links: any[]; total: number; changed_count: number }> {
    return this.request('/desk/links');
  }

  async saveDeskLink(link: any): Promise<{ success: boolean; message: string; our_load_id: string }> {
    return this.request('/desk/links', {
      method: 'POST',
      body: JSON.stringify(link),
    });
  }

  async deleteDeskLink(ourLoadId: string): Promise<{ success: boolean; message: string }> {
    return this.request(`/desk/links/${ourLoadId}`, { method: 'DELETE' });
  }

  async acceptDeskDonorChanges(ourLoadId: string): Promise<{ success: boolean; message: string; link: any }> {
    return this.request(`/desk/links/${ourLoadId}/accept`, { method: 'POST' });
  }

  async dismissDeskDonorChanges(ourLoadId: string): Promise<{ success: boolean; message: string }> {
    return this.request(`/desk/links/${ourLoadId}/dismiss`, { method: 'POST' });
  }

  // --- Стелс-список (Черный список) ---
  async getDeskStealthFirms(): Promise<{ success: boolean; firms: any[]; total: number }> {
    return this.request('/desk/stealth');
  }

  async addDeskStealthFirm(firm: { firm_ati_id: string; firm_name: string; rating?: number; category?: string; notes?: string }): Promise<any> {
    return this.request('/desk/stealth', {
      method: 'POST',
      body: JSON.stringify(firm),
    });
  }

  async deleteDeskStealthFirm(firmAtiId: string): Promise<{ success: boolean; message: string }> {
    return this.request(`/desk/stealth/${firmAtiId}`, { method: 'DELETE' });
  }

  // --- Заметки и CRM-статусы ---
  async getAllDeskQuickNotes(): Promise<{ success: boolean; notes: Record<string, { notes: string; crm_status: string }>; total: number }> {
    return this.request('/desk/notes');
  }

  async getDeskQuickNotes(loadId: string): Promise<{ success: boolean; load_id: string; notes: string; crm_status: string }> {
    return this.request(`/desk/notes/${loadId}`);
  }

  async saveDeskQuickNotes(loadId: string, notes: string, crmStatus: string): Promise<{ success: boolean; message: string }> {
    return this.request(`/desk/notes/${loadId}`, {
      method: 'PUT',
      body: JSON.stringify({ notes, crm_status: crmStatus }),
    });
  }

  // --- Отправка предложений перевозчикам по Email ---
  async sendDeskCarrierEmail(data: {
    response_id?: string;
    load_id?: string;
    load_number?: string;
    carrier_ati_id?: string;
    carrier_email: string;
    subject: string;
    body: string;
  }): Promise<{ success: boolean; message: string }> {
    return this.request('/desk/carrier-emails/send', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async getDeskCarrierEmailLogs(loadId: string): Promise<{ success: boolean; logs: any[]; total: number }> {
    return this.request(`/desk/carrier-emails/${loadId}`);
  }

  // --- Действия: Сдвиг дат, поиск по номеру, поиск зеркал-конкурентов ---
  async searchDeskLoadByNumber(query: string): Promise<{ success: boolean; source: string; loads: any[]; link?: any; message?: string }> {
    return this.request('/desk/loads/search-by-number', {
      method: 'POST',
      body: JSON.stringify({ query }),
    });
  }

  async shiftDeskExpiredDates(): Promise<{ success: boolean; updated_count: number; message: string }> {
    return this.request('/desk/loads/shift-dates', { method: 'POST' });
  }

  async scanDeskCompetitors(loadId?: string): Promise<{ success: boolean; competitors: any[]; total_checked: number; message: string }> {
    return this.request('/desk/loads/competitors', {
      method: 'POST',
      body: JSON.stringify({ load_id: loadId }),
    });
  }

  // --- «Золотая десятка»: Арбитражный скоринг маржинальных грузов ---
  async getGoldenTenLoads(params?: {
    mode?: 'siberia' | 'moscow' | 'all';
    city?: string;
    from?: string;
    radius_from?: number;
    to?: string;
    radius_to?: number;
    min_weight?: number;
    max_weight?: number;
    truck_type?: string;
    payment_type?: string;
    min_rate?: number;
    sort_by?: 'margin' | 'rate' | 'rub_km' | 'score';
    top?: number;
    min_rub_km?: number;
  }): Promise<{
    success: boolean;
    mode: string;
    city_filter: string;
    from?: string;
    radius_from?: number;
    to?: string;
    radius_to?: number;
    min_weight?: number;
    max_weight?: number;
    truck_type?: string;
    payment_type?: string;
    sort_by?: string;
    total: number;
    loads: any[];
    tracked_firms: number;
  }> {
    const q = new URLSearchParams();
    if (params?.mode) q.set('mode', params.mode);
    if (params?.city) q.set('city', params.city);
    if (params?.from) q.set('from', params.from);
    if (params?.radius_from) q.set('radius_from', String(params.radius_from));
    if (params?.to) q.set('to', params.to);
    if (params?.radius_to) q.set('radius_to', String(params.radius_to));
    if (params?.min_weight) q.set('min_weight', String(params.min_weight));
    if (params?.max_weight) q.set('max_weight', String(params.max_weight));
    if (params?.truck_type) q.set('truck_type', params.truck_type);
    if (params?.payment_type) q.set('payment_type', params.payment_type);
    if (params?.min_rate) q.set('min_rate', String(params.min_rate));
    if (params?.sort_by) q.set('sort_by', params.sort_by);
    if (params?.top) q.set('top', String(params.top));
    if (params?.min_rub_km) q.set('min_rub_km', String(params.min_rub_km));
    return this.request(`/desk/golden-ten?${q.toString()}`);
  }

  // --- Логистическая аналитика маршрута (Платон, топливо, время, чистая маржа) ---
  async getRouteAnalytics(params: {
    distance: number;
    weight?: number;
    rate?: number;
    driver_pay?: number;
    diesel_price?: number;
    diesel_norm?: number;
    from_lat?: number;
    from_lon?: number;
    to_lat?: number;
    to_lon?: number;
  }): Promise<{ success: boolean; analytics: any }> {
    const q = new URLSearchParams();
    q.set('distance', String(params.distance || 0));
    if (params.weight) q.set('weight', String(params.weight));
    if (params.rate) q.set('rate', String(params.rate));
    if (params.driver_pay) q.set('driver_pay', String(params.driver_pay));
    if (params.diesel_price) q.set('diesel_price', String(params.diesel_price));
    if (params.diesel_norm) q.set('diesel_norm', String(params.diesel_norm));
    if (params.from_lat) q.set('from_lat', String(params.from_lat));
    if (params.from_lon) q.set('from_lon', String(params.from_lon));
    if (params.to_lat) q.set('to_lat', String(params.to_lat));
    if (params.to_lon) q.set('to_lon', String(params.to_lon));
    return this.request(`/desk/route-analytics?${q.toString()}`);
  }

  // --- Архивные / снятые с публикации заявки ATI.SU (Unpublished Loads) ---
  async getDeskUnpublishedLoads(): Promise<{ success: boolean; total: number; loads: any[] }> {
    return this.request('/desk/loads/unpublished');
  }

  async restoreDeskUnpublishedLoads(loadIds: string[]): Promise<{ success: boolean; message: string }> {
    return this.request('/desk/loads/restore', {
      method: 'POST',
      body: JSON.stringify({ load_ids: loadIds }),
    });
  }

  async deleteDeskUnpublishedLoad(loadId: string): Promise<{ success: boolean; message: string }> {
    return this.request(`/desk/loads/unpublished/${loadId}`, { method: 'DELETE' });
  }

  // --- Управление опросом ATI.SU (Включение / Отключение фонового радара) ---
  async toggleRadarPolling(enabled?: boolean): Promise<{ success: boolean; polling_enabled: boolean; is_running: boolean; status: string; message: string }> {
    return this.request('/ati/radar/toggle', {
      method: 'PUT',
      body: JSON.stringify(enabled !== undefined ? { enabled } : {}),
    });
  }

  // --- Настройки менеджеров и распределение заявок (Централизованно в SQLite doclogista.db) ---
  async getDeskManagers(): Promise<{ success: boolean; managers: ManagerConfig[] }> {
    return this.request('/desk/managers');
  }

  async saveDeskManagers(managers: ManagerConfig[]): Promise<{ success: boolean; message: string; managers: ManagerConfig[] }> {
    return this.request('/desk/managers', {
      method: 'PUT',
      body: JSON.stringify({ managers }),
    });
  }

  async assignLoadToManager(managerId: string, loadId: string): Promise<{ success: boolean; message: string; load_id: string; manager_id: string; assigned_name: string; managers: ManagerConfig[] }> {
    return this.request('/desk/managers/assign', {
      method: 'POST',
      body: JSON.stringify({ manager_id: managerId, load_id: loadId }),
    });
  }

  async reassignAllLoads(fromManagerId: string, toManagerId: string): Promise<{ success: boolean; transferred: number; message: string; from_manager: string; to_manager: string; managers: ManagerConfig[] }> {
    return this.request('/desk/managers/reassign-all', {
      method: 'POST',
      body: JSON.stringify({ from_manager_id: fromManagerId, to_manager_id: toManagerId }),
    });
  }

  async getDailyQuota(): Promise<{ success: boolean; daily_quota: DailyQuotaStatus; details?: any }> {
    return this.request('/desk/quota');
  }
}

export type { ManagerConfig, Employee } from '../types';

export const api = new ApiClient();
