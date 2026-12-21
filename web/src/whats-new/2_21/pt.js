// Semaphore 2.21, pt: a translation of en.js, with the same ids.
export default {
  items: {
    'ai-agents': {
      title: 'Execute agentes de IA como tarefas',
      text: 'Um novo tipo de modelo inicia o Claude Code ou o Codex no seu repositório com um prompt. O agente trabalha sozinho, usa os servidores MCP que lhe indicar e escreve cada passo no registo da tarefa.',
    },
    'managed-inventory': {
      title: 'Edite os hosts do inventário na interface',
      text: 'Um inventário gerido guarda hosts, grupos e variáveis como registos, em vez de um texto longo. Adicione um host, altere as suas variáveis ou desative-o para as próximas execuções sem editar um ficheiro.',
    },
    'built-in-help': {
      title: 'Ajuda ao lado de cada formulário',
      text: 'As caixas de diálogo e as definições do projeto explicam agora os seus campos num painel ao lado do formulário. A ajuda faz parte do Semaphore: funciona sem internet e no idioma da interface.',
    },
    hosts: {
      title: 'Todos os hosts das suas tarefas numa página',
      text: 'A página Hosts lista os hosts em que as suas tarefas Ansible correram, com o resultado da última execução. Encontre hosts com falhas, inacessíveis ou em que nenhuma tarefa tocou há um mês, sem abrir registos.',
    },
    'workflow-schedules': {
      title: 'Inicie workflows de acordo com um agendamento',
      text: 'Um agendamento pode agora executar um workflow, e não apenas um modelo. Escolha um workflow como aquilo que o agendamento executa e toda a cadeia de tarefas arranca a horas.',
    },
  },
};
