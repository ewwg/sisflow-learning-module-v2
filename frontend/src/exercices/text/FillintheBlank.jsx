import React, { useState } from 'react';

export default function TestQuiz() {
  // Задание: заполнить пропуски в коде
  // Помечаем пропуски специальным токеном "__BLANK__"
  const challenge = {
    title: "Инициализация канала и запуск горутины",
    description: "Заполните пропуски в коде, чтобы правильно создать небуферизованный канал для целых чисел и запустить горутину-воркер.",
    codeParts: [
      "func worker(ch __BLANK_1__(chan int)) {\n    val := <-ch\n    fmt.Println(val)\n}\n\nfunc main() {\n    // Создаем небуферизованный канал\n    ch := __BLANK_2__(make)(chan int)\n\n    // Запускаем воркер асинхронно\n    __BLANK_3__(go) worker(ch)\n\n    ch <- 42\n}"
    ],
    blanks: {
      BLANK_1: { placeholder: "тип", answer: "chan int", hint: "Укажите тип канала" },
      BLANK_2: { placeholder: "функция", answer: "make", hint: "Функция выделения памяти для каналов/мап" },
      BLANK_3: { placeholder: "оператор", answer: "go", hint: "Ключевое слово для запуска горутины" }
    },
    explanation: "Для создания каналов в Go используется встроенная функция make, тип канала объявляется как chan T, а для запуска асинхронной функции применяется ключевое слово go."
  };

  // Более чистая структура для рендеринга интерактивных строк кода с инпутами:
  const codeLines = [
    { text: "func worker(ch " },
    { type: "blank", id: "BLANK_1", answer: "chan int" },
    { text: ") {\n    val := <-ch\n}\n\nfunc main() {\n    // Создаем канал\n    ch := " },
    { type: "blank", id: "BLANK_2", answer: "make" },
    { text: "(chan int)\n\n    // Запускаем горутину\n    " },
    { type: "blank", id: "BLANK_3", answer: "go" },
    { text: " worker(ch)\n    ch <- 42\n}" }
  ];

  const [inputs, setInputs] = useState({
    BLANK_1: "",
    BLANK_2: "",
    BLANK_3: ""
  });

  const [isSubmitted, setIsSubmitted] = useState(false);
  const [results, setResults] = useState({});

  const handleInputChange = (id, value) => {
    if (isSubmitted) return;
    setInputs(prev => ({ ...prev, [id]: value }));
  };

  const checkAnswers = () => {
    const newResults = {};
    let allCorrect = true;

    Object.keys(challenge.blanks).forEach(id => {
      const userVal = inputs[id].trim().toLowerCase();
      const correctVal = challenge.blanks[id].answer.toLowerCase();
      const isMatch = userVal === correctVal;
      newResults[id] = isMatch;
      if (!isMatch) allCorrect = false;
    });

    setResults(newResults);
    setIsSubmitted(true);
  };

  const resetQuiz = () => {
    setInputs({ BLANK_1: "", BLANK_2: "", BLANK_3: "" });
    setIsSubmitted(false);
    setResults({});
  };

  const styles = {
    wrapper: {
      minHeight: '100vh',
      backgroundColor: '#0f172a',
      color: '#f8fafc',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',
      padding: '20px',
      boxSizing: 'border-box'
    },
    card: {
      width: '100%',
      maxWidth: '640px',
      backgroundColor: '#1e293b',
      borderRadius: '24px',
      padding: '32px',
      boxShadow: '0 20px 25px -5px rgba(0, 0, 0, 0.3)',
      border: '1px solid #334155',
      boxSizing: 'border-box'
    },
    title: {
      fontSize: '18px',
      fontWeight: 'bold',
      marginBottom: '8px',
      lineHeight: '1.4'
    },
    subtitle: {
      fontSize: '13px',
      color: '#94a3b8',
      marginBottom: '20px'
    },
    codeBox: {
      backgroundColor: '#0b0f19',
      border: '1px solid #334155',
      borderRadius: '16px',
      padding: '16px',
      fontFamily: 'monospace',
      fontSize: '13px',
      color: '#cbd5e1',
      marginBottom: '20px',
      overflowX: 'auto',
      whiteSpace: 'pre-wrap',
      lineHeight: '1.7',
      boxSizing: 'border-box'
    },
    inputField: (isCorrectState, isSubmittedState) => {
      let borderColor = '#334155';
      let bg = '#1e293b';
      let color = '#38bdf8';

      if (isSubmittedState) {
        if (isCorrectState) {
          borderColor = '#10b981';
          bg = 'rgba(16, 185, 129, 0.1)';
          color = '#34d399';
        } else {
          borderColor = '#f43f5e';
          bg = 'rgba(244, 63, 94, 0.1)';
          color = '#fb7185';
        }
      }

      return {
        backgroundColor: bg,
        border: `1px solid ${borderColor}`,
        borderRadius: '8px',
        color: color,
        padding: '4px 8px',
        fontSize: '13px',
        fontFamily: 'monospace',
        outline: 'none',
        width: '110px',
        textAlign: 'center',
        display: 'inline-block',
        margin: '0 4px',
        boxSizing: 'border-box'
      };
    },
    actionBtn: (enabled) => ({
      width: '100%',
      padding: '16px',
      backgroundColor: enabled ? '#6366f1' : '#334155',
      color: enabled ? '#fff' : '#94a3b8',
      border: 'none',
      borderRadius: '14px',
      fontSize: '15px',
      fontWeight: 'bold',
      cursor: enabled ? 'pointer' : 'not-allowed',
      boxSizing: 'border-box'
    })
  };

  const isFormFilled = Object.values(inputs).every(val => val.trim().length > 0);
  const allCorrect = Object.values(results).every(Boolean) && isSubmitted;

  return (
    <div style={styles.wrapper}>
      <div style={styles.card}>
        <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '11px', color: '#94a3b8', marginBottom: '12px', textTransform: 'uppercase', letterSpacing: '1px' }}>
          <span>Code Gap / Заполнение пропусков</span>
          <span style={{ color: '#818cf8' }}>Практика синтаксиса</span>
        </div>
        
        <h2 style={styles.title}>{challenge.title}</h2>
        <p style={styles.subtitle}>{challenge.description}</p>

        {/* Блок кода с полями ввода */}
        <div style={styles.codeBox}>
          {codeLines.map((part, index) => {
            if (part.type === 'blank') {
              const isCorrect = results[part.id];
              return (
                <input
                  key={index}
                  type="text"
                  placeholder="..."
                  value={inputs[part.id]}
                  disabled={isSubmitted}
                  onChange={(e) => handleInputChange(part.id, e.target.value)}
                  style={styles.inputField(isCorrect, isSubmitted)}
                />
              );
            }
            return <span key={index}>{part.text}</span>;
          })}
        </div>

        {/* Подсказки или статус */}
        {!isSubmitted && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', marginBottom: '20px' }}>
            <span style={{ fontSize: '12px', color: '#64748b', fontWeight: 'bold' }}>💡 Подсказки к пропускам:</span>
            {Object.keys(challenge.blanks).map(key => (
              <span key={key} style={{ fontSize: '12px', color: '#94a3b8' }}>
                • <strong style={{ color: '#cbd5e1' }}>{key}:</strong> {challenge.blanks[key].hint}
              </span>
            ))}
          </div>
        )}

        {/* Блок обратной связи после отправки */}
        {isSubmitted && (
          <div style={{ 
            padding: '16px', borderRadius: '14px', marginBottom: '20px',
            backgroundColor: allCorrect ? 'rgba(16, 185, 129, 0.1)' : 'rgba(244, 63, 94, 0.1)',
            border: `1px solid ${allCorrect ? '#10b981' : '#f43f5e'}`
          }}>
            <h3 style={{ fontSize: '15px', fontWeight: 'bold', marginBottom: '4px', color: allCorrect ? '#34d399' : '#fb7185' }}>
              {allCorrect ? '🎉 Великолепно! Все пропуски заполнены верно.' : '⚠️ Есть ошибки в ответах. Проверьте выделенные поля.'}
            </h3>
            <p style={{ fontSize: '13px', color: '#cbd5e1', lineHeight: '1.4', marginTop: '6px' }}>
              {challenge.explanation}
            </p>
          </div>
        )}

        {/* Кнопка действия */}
        {!isSubmitted ? (
          <button 
            style={styles.actionBtn(isFormFilled)} 
            disabled={!isFormFilled}
            onClick={checkAnswers}
          >
            Проверить код
          </button>
        ) : (
          <button style={styles.actionBtn(true)} onClick={resetQuiz}>
            Пройти заново
          </button>
        )}

      </div>
    </div>
  );
}