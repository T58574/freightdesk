import React, { useState } from 'react';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import { api } from '../../lib/api';
import type { User } from '../../types';
import { Truck } from 'lucide-react';

export interface LoginViewProps {
  onLoginSuccess: (user: User) => void;
}

export const LoginView: React.FC<LoginViewProps> = ({ onLoginSuccess }) => {
  const [isRegister, setIsRegister] = useState(false);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [name, setName] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError('');

    try {
      if (isRegister) {
        if (password !== confirmPassword) {
          setError('Введенные пароли не совпадают');
          setIsLoading(false);
          return;
        }

        const res = await api.register({
          email: email.trim(),
          password,
          full_name: name.trim() || 'Логист',
          company_name: 'Моя организация',
          inn: '',
        });
        onLoginSuccess(res.user);
      } else {
        const res = await api.login(email.trim(), password);
        onLoginSuccess(res.user);
      }
    } catch (err: any) {
      setError(err.message || (isRegister ? 'Ошибка регистрации' : 'Неверный email или пароль'));
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#F4F5F6] dark:bg-[#16181B] flex items-center justify-center p-4 select-none">
      <div className="w-full max-w-sm bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] rounded-xl shadow-lg p-6 space-y-5">
        {/* Логотип и заголовок */}
        <div className="text-center space-y-1.5">
          <div className="w-10 h-10 rounded-lg bg-[#D97706] text-white flex items-center justify-center font-bold text-sm mx-auto shadow-xs">
            <Truck className="w-5 h-5" />
          </div>
          <h2 className="text-lg font-bold tracking-tight text-[#181A1F] dark:text-[#EAECEF] uppercase">
            DocLogista
          </h2>
          <p className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
            {isRegister ? 'Создание учетной записи' : 'Вход в рабочий кабинет'}
          </p>
        </div>

        {error && (
          <div className="p-2.5 rounded bg-[#FEE2E2] dark:bg-[#450A0A] text-[#DC2626] dark:text-[#EF4444] border border-[#FCA5A5] dark:border-[#7F1D1D] text-xs">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-3 text-xs">
          {isRegister && (
            <Input
              label="Ваше имя"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Алексей"
              required
            />
          )}

          <Input
            label={isRegister ? 'Email' : 'Логин или Email'}
            type={isRegister ? 'email' : 'text'}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder={isRegister ? 'admin@company.ru' : 'admin'}
            required
            autoComplete="username"
          />

          <Input
            label="Пароль"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="admin"
            required
            autoComplete="current-password"
          />

          {isRegister && (
            <Input
              label="Повторите пароль"
              type="password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              placeholder="••••••••"
              required
            />
          )}

          <Button type="submit" variant="primary" className="w-full mt-2" isLoading={isLoading}>
            {isRegister ? 'Зарегистрироваться' : 'Войти'}
          </Button>
        </form>

        <div className="pt-3 border-t border-[#E2E4E8] dark:border-[#2E333D] text-center">
          <button
            type="button"
            onClick={() => {
              setIsRegister(!isRegister);
              setError('');
            }}
            className="text-xs text-[#D97706] hover:text-[#B45309] font-medium cursor-pointer transition-colors"
          >
            {isRegister ? 'Уже есть аккаунт? Войти' : 'Нет аккаунта? Зарегистрироваться'}
          </button>
        </div>
      </div>
    </div>
  );
};
