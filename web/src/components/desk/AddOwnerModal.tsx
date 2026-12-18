import React, { useState } from 'react';
import { Modal } from '../ui/Modal';
import { Input } from '../ui/Input';
import { Button } from '../ui/Button';

export interface AddOwnerModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSave: (atiId: string, firmName: string, inn: string, city: string) => Promise<void>;
}

export const AddOwnerModal: React.FC<AddOwnerModalProps> = ({
  isOpen,
  onClose,
  onSave,
}) => {
  const [newAtiId, setNewAtiId] = useState<string>('');
  const [newFirmName, setNewFirmName] = useState<string>('');
  const [newInn, setNewInn] = useState<string>('');
  const [newCity, setNewCity] = useState<string>('');
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newAtiId.trim()) return;
    setIsSubmitting(true);
    try {
      await onSave(newAtiId.trim(), newFirmName.trim(), newInn.trim(), newCity.trim());
      setNewAtiId('');
      setNewFirmName('');
      setNewInn('');
      setNewCity('');
      onClose();
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Добавить контрагента в базу">
      <form onSubmit={handleSubmit} className="p-4 space-y-3.5 text-xs">
        <div>
          <label className="font-medium text-[var(--text-primary)] block mb-1">
            Код ATI.SU (ATI ID) *
          </label>
          <Input
            value={newAtiId}
            onChange={(e) => setNewAtiId(e.target.value)}
            placeholder="например: 1865100 или 661971"
            required
            className="h-8"
          />
        </div>
        <div>
          <label className="font-medium text-[var(--text-primary)] block mb-1">
            Название организации / Бренд
          </label>
          <Input
            value={newFirmName}
            onChange={(e) => setNewFirmName(e.target.value)}
            placeholder="ООО «Демо Логистика»"
            className="h-8"
          />
        </div>
        <div className="grid grid-cols-2 gap-2">
          <div>
            <label className="font-medium text-[var(--text-primary)] block mb-1">ИНН</label>
            <Input
              value={newInn}
              onChange={(e) => setNewInn(e.target.value)}
              placeholder="7701234567"
              className="h-8"
            />
          </div>
          <div>
            <label className="font-medium text-[var(--text-primary)] block mb-1">Город</label>
            <Input
              value={newCity}
              onChange={(e) => setNewCity(e.target.value)}
              placeholder="Екатеринбург"
              className="h-8"
            />
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-3 border-t border-[var(--border-subtle)]">
          <Button type="button" variant="outline" size="sm" onClick={onClose} disabled={isSubmitting}>
            Отмена
          </Button>
          <Button type="submit" variant="primary" size="sm" disabled={isSubmitting}>
            {isSubmitting ? 'Сохранение...' : 'Сохранить и отслеживать'}
          </Button>
        </div>
      </form>
    </Modal>
  );
};
