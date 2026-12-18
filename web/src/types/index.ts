export type UserRole = 'dispatcher' | 'admin' | 'accountant';

export interface User {
  id: string;
  company_id: string;
  email: string;
  full_name: string;
  role: UserRole;
  created_at: string;
}

export interface Company {
  id: string;
  name: string;
  inn: string;
  kpp: string;
  ogrn: string;
  address: string;
  director_title?: string;
  director_name?: string;
  phone?: string;
  email?: string;
  bank_name?: string;
  bik?: string;
  corr_account?: string;
  curr_account?: string;
  basis?: string;
}

export interface ATICredentials {
  ati_id: string;
  token_masked?: string;
  has_token: boolean;
  stealth_list_id: string;
  polling_enabled: boolean;
  token_status: string;
  last_poll_at?: string;
}

export interface FacsimileStatus {
  has_stamp: boolean;
  has_signature: boolean;
  stamp_filename?: string;
  signature_filename?: string;
  stamp_url?: string;
  signature_url?: string;
}

export interface SettingsResponse {
  user: User;
  company: Company;
  ati: ATICredentials;
  facsimiles: FacsimileStatus;
}

export interface DailyQuotaStatus {
  published_today: number;
  daily_limit: number;
  remaining: number;
  updates_today: number;
  updates_limit: number;
  updates_remaining: number;
  contacts_count: number;
  api_requests_today?: number;
  reset_at_utc: string;
}

export interface RadarStatus {
  configured: boolean;
  ati_id: string;
  status: string;
  polling_enabled: boolean;
  is_running?: boolean;
  last_poll_at?: string | null;
  orders_count: number;
  daily_quota?: DailyQuotaStatus;
  usage_statistics?: any;
}

export interface Employee {
  id: string;
  name: string;
  role?: string;
  phone?: string;
  email?: string;
  telegram?: string;
  keyword: string;
  contactId?: string;
  status?: 'active' | 'vacation' | 'duty' | 'inactive';
  color?: string;
  max_loads?: number;
  assigned_load_ids?: string[];
}

export type ManagerConfig = Employee;

export interface DriverPassportPII {
  series: string;
  number: string;
  issued_by: string;
  issue_date: string;
  dept_code: string;
  registration_address: string;
  birth_date: string;
}

export interface Driver {
  id: string;
  company_id: string;
  full_name: string;
  phone: string;
  passport?: DriverPassportPII;
  passport_series_num?: string;
  license_number: string;
  status: 'active' | 'archived' | 'on_trip';
  rating: number;
  created_at: string;
}

export interface Vehicle {
  id: string;
  company_id: string;
  type: 'tractor' | 'trailer';
  make_model: string;
  plate_number: string;
  sts_number: string;
  capacity_ton: number;
  volume_m3: number;
}

export interface ATIOrder {
  id: string;
  company_id: string;
  ati_order_id: string;
  order_number: string;
  status: 'new' | 'assigned' | 'in_transit' | 'unloaded' | 'closed' | 'canceled';
  route_from: string;
  route_to: string;
  cargo_info: string;
  rate_nds: number;
  rate_nonds: number;
  distance_km: number;
  rate_per_km: number;
  shipper_info: string;
  donor_load_id?: string;
  donor_rate?: number;
  margin_rub?: number;
  driver_id?: string;
  tractor_id?: string;
  trailer_id?: string;
  generated_doc_id?: string;
  state_hash: string;
  created_at: string;
  updated_at: string;
}

export interface DocumentItem {
  id: string;
  company_id: string;
  type: 'order_agreement' | 'labor_contract' | 'vehicle_lease';
  doc_number: string;
  order_id?: string;
  driver_id?: string;
  file_path: string;
  docx_path?: string;
  status: 'draft' | 'generated' | 'signed' | 'archived';
  created_at: string;
  updated_at: string;
}

export interface GenerateDocRequest {
  doc_type: 'order_agreement' | 'labor_contract' | 'vehicle_lease';
  driver_id: string;
  tractor_id?: string;
  trailer_id?: string;
  order_id?: string;
  has_stamp?: boolean;
  has_signature?: boolean;
}

export interface GenerateDocResponse {
  success: boolean;
  document: DocumentItem;
  pdf_download_url: string;
  docx_download_url: string;
  pdf_size: number;
  docx_size: number;
}

export interface UploadFile {
  id: string;
  company_id: string;
  category: string;
  original_name: string;
  relative_path: string;
  mime_type: string;
  size_bytes: number;
  is_private: boolean;
  created_at: string;
}

export interface OCRFieldInfo {
  value: string;
  confidence: number;
}

export interface ParsedDocument {
  doc_type: 'passport_rf' | 'sts_vehicle' | 'driver_license';
  fields: Record<string, OCRFieldInfo>;
}

export interface OCRLine {
  text: string;
  confidence: number;
  box: number[][];
}

export interface OCRResult {
  success: boolean;
  filename: string;
  raw_lines_count: number;
  lines: OCRLine[];
  parsed_document: ParsedDocument;
}

export interface OCRProcessResponse {
  success: boolean;
  upload_id: string;
  ocr_result: OCRResult;
  created_driver_id?: string;
}

// ==========================================
// DESKLOGISTA: ТИПЫ ДИСПЕТЧЕРСКОГО ТЕРМИНАЛА
// ==========================================

export interface CargoOwner {
  id: number;
  company_id: string;
  ati_id: string;
  inn: string;
  name: string;
  brand: string;
  city: string;
  rating: number;
  score_desc: string;
  claims_count: number;
  recommendations_count: number;
  traffic_light: 'Green' | 'Yellow' | 'Red' | string;
  contact_info_changed: string;
  contacts_json: string;
  raw_data: string;
  notes: string;
  is_tracked: boolean;
  last_loads_snapshot: string;
  created_at: string;
  updated_at: string;
}

export interface ClonedLoadLink {
  id: number;
  company_id: string;
  our_load_id: string;
  our_load_number: string;
  donor_load_id: string;
  donor_load_number: string;
  donor_firm_id: string;
  donor_firm_name: string;
  donor_logist_name: string;
  donor_logist_phone: string;
  donor_logist_email: string;
  donor_rate_nds: number;
  donor_rate_nonds: number;
  our_rate: number;
  margin: number;
  route_from: string;
  route_to: string;
  raw_donor_json: string;
  donor_change_notice: string;
  donor_is_changed: boolean;
  live_donor_json: string;
  manual_note: boolean;
  created_at: string;
}

export interface OwnerRadarEvent {
  id: number;
  company_id: string;
  ati_id: string;
  firm_name: string;
  event_type: 'new_load' | 'rate_changed' | 'closed' | string;
  load_id: string;
  load_number: string;
  route: string;
  cargo_info: string;
  rate_info: string;
  distance: number;
  rate_per_km: string;
  is_linked: boolean;
  linked_our_number: string;
  message: string;
  raw_json: string;
  created_at: string;
}

export interface StealthFirm {
  firm_ati_id: string;
  company_id: string;
  firm_name: string;
  rating: number;
  category: 'base' | 'competitor' | 'custom' | string;
  notes: string;
  added_at: string;
}

export interface CarrierEmailLog {
  id: number;
  company_id: string;
  response_id: string;
  load_id: string;
  load_number: string;
  carrier_ati_id: string;
  carrier_email: string;
  subject: string;
  sent_at: string;
  status: 'sent' | 'failed' | string;
}

export interface LoadQuickNote {
  load_id: string;
  notes: string;
  crm_status: string;
}

export interface CompareDiffItem {
  param: string;
  local_val: string;
  live_val: string;
  status: string;
  severity: 'info' | 'warn' | 'danger' | 'success';
}

export interface CompareOwnerResponse {
  success: boolean;
  ati_id: string;
  differences: CompareDiffItem[];
  has_changes: boolean;
  local_snapshot: CargoOwner;
  checked_at: string;
}

export interface ATIResponse {
  response_id: string;
  load_id: string;
  carrier_id: string;
  carrier_name: string;
  carrier_inn: string;
  carrier_phone: string;
  carrier_email?: string;
  price_nds: number;
  price_no_nds: number;
  comment: string;
  created_at: string;
}

export interface CounterOffer {
  offer_id: string;
  cargo_id: string;
  carrier_name: string;
  price: number;
  currency: string;
  state: string;
  created_at: string;
}

export interface CitySearchResult {
  city_id: number;
  city_name: string;
  score?: number;
}

export interface CloneLocation {
  city_id?: number;
  city?: string;
  street?: string;
  ready?: boolean;
}

export interface CloneCargo {
  cargo_type?: string;
  cargo_type_id?: number;
  weight?: number;
  volume?: number;
  length?: number;
  width?: number;
  height?: number;
  diameter?: number;
  dogruz_type?: number;
}

export interface CloneTransport {
  car_type?: number;
  car_type_string?: string;
  loading_type?: number;
  loading_logical_operator?: number | string;
  loading_logical_operator_str?: 'OR' | 'AND';
  unloading_type?: number;
  unloading_logical_operator?: number | string;
  unloading_logical_operator_str?: 'OR' | 'AND';
  trucks_quantity?: number;
  koniki?: boolean;
  stsepka?: boolean;
  pnevmohod?: boolean;
  tir?: boolean;
  cmr?: boolean;
  t1?: boolean;
  san_passport?: boolean;
}

export interface ClonePayment {
  currency_id?: number;
  money_type?: number;
  sum_with_nds?: number;
  sum_without_nds?: number;
  pay_days?: number;
  pay_days_enabled?: boolean;
  fixed_rate?: boolean;
  torg?: boolean;
  prepay_percent?: number;
  prepay_percent_enabled?: boolean;
  on_unloading?: boolean;
}

export interface StealthClonePayload {
  donor_load_id: string;
  donor_rate: number;
  our_rate: number;
  stealth_list_id?: string;
  raw_notes?: string;
  route_from?: string;
  route_to?: string;
  cargo_info?: string;
  donor_firm_name?: string;
  donor_logist_name?: string;
  donor_phone?: string;
  donor_email?: string;
  donor_ati_id?: string;
  internal_comment?: string;
  first_date?: string;
  last_date?: string;
  date_type?: number;
  ready?: boolean;
  loading?: CloneLocation;
  unloading?: CloneLocation;
  cargo?: CloneCargo;
  transport?: CloneTransport;
  payment?: ClonePayment;
}

