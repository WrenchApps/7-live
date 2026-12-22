# Escolhas
O servidor deriva as datas civis no fuso informado. A consulta lê os hábitos vigentes por intervalo em vez de emitir uma consulta por dia. O calendário retorna detalhes suficientes para que trocar o dia selecionado não exija outra chamada.
A sequência percorre blocos de 31 datas, sem limite artificial, e para no primeiro dia passado incompleto ou sem meta. O filtro por pilar nunca altera a sequência geral.
