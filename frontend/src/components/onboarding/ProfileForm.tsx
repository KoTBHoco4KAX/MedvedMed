import { useState, type FormEvent } from 'react'
import type { AuthProfile } from '../../api'

type Props = {
  firstName: string
  onSubmit: (profile: AuthProfile) => Promise<void>
}

export function ProfileForm({ firstName, onSubmit }: Props) {
  const [sex, setSex] = useState<number>(0)
  const [birthDate, setBirthDate] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (sex !== 1 && sex !== 2) {
      setError('Выберите пол.')
      return
    }
    if (!birthDate) {
      setError('Укажите дату рождения.')
      return
    }
    setBusy(true)
    setError('')
    try {
      await onSubmit({ sex, birthDate })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось сохранить анкету.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={(event) => void handleSubmit(event)} className="flex flex-col gap-4">
      <div>
        <h1 className="text-lg font-semibold text-ink">Заполните анкету</h1>
        <p className="mt-1 text-[13px] leading-relaxed text-muted">
          {firstName ? `${firstName}, ` : ''}Telegram не передаёт пол и дату рождения. Эти данные нужны,
          чтобы задать корректные медицинские вопросы.
        </p>
      </div>

      <fieldset>
        <legend className="mb-2 text-[13px] font-medium text-ink">Пол</legend>
        <div className="grid grid-cols-2 gap-2">
          {[
            { value: 1, label: 'Мужской' },
            { value: 2, label: 'Женский' },
          ].map((option) => (
            <button
              key={option.value}
              type="button"
              onClick={() => setSex(option.value)}
              className={`h-11 rounded-xl border text-[14px] font-medium transition-colors ${
                sex === option.value
                  ? 'border-brand bg-brand text-white'
                  : 'border-line bg-white text-ink hover:bg-canvas'
              }`}
            >
              {option.label}
            </button>
          ))}
        </div>
      </fieldset>

      <label className="flex flex-col gap-1.5 text-[13px] font-medium text-ink">
        Дата рождения
        <input
          type="date"
          value={birthDate}
          max={new Date().toISOString().slice(0, 10)}
          onChange={(event) => setBirthDate(event.target.value)}
          className="h-11 rounded-xl border border-line bg-white px-3 text-[15px] font-normal text-ink outline-none focus:border-brand"
        />
      </label>

      {error !== '' && <p className="text-[13px] leading-relaxed text-danger">{error}</p>}

      <button
        type="submit"
        disabled={busy}
        className="h-11 w-full rounded-xl bg-brand text-[15px] font-medium text-white transition-colors hover:bg-brand-hover disabled:opacity-60"
      >
        {busy ? 'Сохраняем…' : 'Начать опрос'}
      </button>
    </form>
  )
}
