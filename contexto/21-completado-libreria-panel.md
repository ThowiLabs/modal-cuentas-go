# Completado 21: libreria 100% integrable (panel con DB)

- cuentas: ResolverUnica/Filtrar/ElegirAuto/EvaluarAlarmas puros,
  Perfil con tags JSON, NuevoPerfil validado, Limites{} usa el
  limite por defecto. El CLI usa el resolver de la libreria y
  conserva su selector interactivo (ErrSinCuentaElegida).
- modalapi: CreditoDeCuentas/UsablesDeCuentas/VerificarCuentas/
  VerificarToken/TareasCorriendo/EsperarURL en paralelo con error
  por cuenta; IniciarLogin (URL para el panel, Esperar devuelve el
  token); RevisionesCuentas (doctor) e Informe (reporte) como
  datos; el CLI doctor los usa.
- guardia: de internal/guardia a paquete publico guardia.
- docs/libreria.md: seccion "Panel con base de datos" con login,
  guardado en DB en texto plano y multi-cuenta. Limitacion
  documentada: el flujo de login exige navegador en la misma
  maquina (127.0.0.1), igual que el CLI oficial.
- Verificado con un programa externo (modulo aparte, replace
  local) simulando un panel: perfiles JSON ida/vuelta, credito de
  8 cuentas, auto elige botsorah, alarmas, VerificarToken, tareas,
  doctor, informe, guardia importable y flujo de login creado con
  URL y codigo reales (sin autorizar).
