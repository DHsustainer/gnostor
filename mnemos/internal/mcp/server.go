package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/dhsustainer/gnostor/mnemos/internal/config"
	"github.com/dhsustainer/gnostor/mnemos/internal/db"
	"github.com/dhsustainer/gnostor/mnemos/internal/embeddings"
	"github.com/dhsustainer/gnostor/mnemos/internal/synthesizer"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	name      string
	version   string
	db        *db.DB
	embedder  embeddings.Embedder
	cfg       *config.Config
	mcpServer *mcp.Server
}

func NewServer(name, version string, database *db.DB, embedder embeddings.Embedder, cfg *config.Config) *Server {
	if cfg == nil {
		cfg = config.Default()
	}
	return &Server{
		name:     name,
		version:  version,
		db:       database,
		embedder: embedder,
		cfg:      cfg,
	}
}

func (s *Server) Start() error {
	s.mcpServer = mcp.NewServer(&mcp.Implementation{
		Name:    s.name,
		Version: s.version,
	}, &mcp.ServerOptions{
		Instructions: "Motor de memoria persistente de 3 capas para Gnostor. Expone 18 herramientas para gestionar episodios, hechos, recuerdos centrales, identidad y perfiles de usuario.",
	})

	s.registerTools()

	if err := s.mcpServer.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("failed to serve MCP: %w", err)
	}

	return nil
}

func (s *Server) Stop() error {
	return nil
}

func (s *Server) registerTools() {
	s.registerMemoryRemember()
	s.registerMemoryRecall()
	s.registerMemoryForget()
	s.registerMemoryLearn()
	s.registerMemoryQuery()
	s.registerMemoryConsolidate()
	s.registerMemoryDefineIdentity()
	s.registerMemoryGetIdentity()
	s.registerMemoryUpdateProfile()
	s.registerMemoryGetProfile()
	s.registerMemoryRememberCore()
	s.registerMemoryRecallCore()
	s.registerMemoryShare()
	s.registerMemorySearch()
	s.registerMemoryPrune()
	s.registerMemoryStats()
	s.registerMemoryExport()
	s.registerMemoryImport()
	s.registerMemorySynthesize()
}

func (s *Server) registerMemoryRemember() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_remember",
		Description: "Crea un nuevo episodio en la memoria a corto plazo (capa caliente). Los episodios expiran después de 7 días.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		ep := &db.Episode{
			SessionID:   getString(args, "session_id"),
			AgentID:     getString(args, "agent_id"),
			UserID:      getString(args, "user_id"),
			Project:     getString(args, "project"),
			Title:       getString(args, "title"),
			Type:        db.EpisodeType(getString(args, "type")),
			Content:     getString(args, "content"),
			TopicKey:    getString(args, "topic_key"),
			Importance:  getInt(args, "importance", 5),
			Emotion:     getString(args, "emotion"),
			PrivacyTier: db.PrivacyTier(getStringDefault(args, "privacy_tier", "public")),
			Language:    getStringDefault(args, "language", "es"),
			Tags:        getStringSlice(args, "tags"),
		}

		if err := s.db.CreateEpisode(ctx, ep); err != nil {
			return toolError(fmt.Sprintf("Error al crear episodio: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"id":      ep.ID,
			"message": fmt.Sprintf("Episodio creado con ID %d", ep.ID),
		}), nil
	})
}

func (s *Server) registerMemoryRecall() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_recall",
		Description: "Busca episodios en la memoria a corto plazo (capa caliente) usando filtros.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		opts := db.ListEpisodesOptions{
			AgentID:       getString(args, "agent_id"),
			UserID:        getString(args, "user_id"),
			SessionID:     getString(args, "session_id"),
			Project:       getString(args, "project"),
			Type:          db.EpisodeType(getString(args, "type")),
			TopicKey:      getString(args, "topic_key"),
			MinImportance: getInt(args, "min_importance", 0),
			Limit:         getInt(args, "limit", 10),
			Offset:        getInt(args, "offset", 0),
			OrderBy:       getStringDefault(args, "order_by", "created_at"),
			Ascending:     getBool(args, "ascending"),
		}

		episodes, err := s.db.ListEpisodes(ctx, opts)
		if err != nil {
			return toolError(fmt.Sprintf("Error al buscar episodios: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success":  true,
			"count":    len(episodes),
			"episodes": episodes,
		}), nil
	})
}

func (s *Server) registerMemoryForget() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_forget",
		Description: "Elimina un episodio específico de la memoria.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		id := getInt64(args, "id")
		if id == 0 {
			return toolError("ID de episodio requerido"), nil
		}

		if err := s.db.DeleteEpisode(ctx, id); err != nil {
			return toolError(fmt.Sprintf("Error al eliminar episodio: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"message": fmt.Sprintf("Episodio %d eliminado", id),
		}), nil
	})
}

func (s *Server) registerMemoryLearn() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_learn",
		Description: "Crea o actualiza un hecho en la memoria semántica (capa templada). Los hechos se consolidan de episodios repetidos.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		fact := &db.Fact{
			AgentID:     getString(args, "agent_id"),
			UserID:      getString(args, "user_id"),
			Project:     getString(args, "project"),
			Title:       getString(args, "title"),
			Type:        db.FactType(getString(args, "type")),
			Content:     getString(args, "content"),
			TopicKey:    getString(args, "topic_key"),
			Importance:  getInt(args, "importance", 5),
			Confidence:  getFloat(args, "confidence", 0.8),
			PrivacyTier: db.PrivacyTier(getStringDefault(args, "privacy_tier", "public")),
			Tags:        getStringSliceJoined(args, "tags"),
		}

		opts := db.UpsertFactOptions{
			AgentID:  fact.AgentID,
			UserID:   fact.UserID,
			Project:  fact.Project,
			TopicKey: fact.TopicKey,
		}

		if err := s.db.UpsertFact(ctx, opts, fact); err != nil {
			return toolError(fmt.Sprintf("Error al crear/actualizar hecho: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"id":      fact.ID,
			"message": fmt.Sprintf("Hecho guardado con ID %d", fact.ID),
		}), nil
	})
}

func (s *Server) registerMemoryQuery() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_query",
		Description: "Busca hechos en la memoria semántica (capa templada) usando búsqueda de texto completo.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		query := getString(args, "query")
		if query == "" {
			return toolError("Consulta requerida"), nil
		}

		limit := getInt(args, "limit", 10)
		facts, err := s.db.SearchFacts(ctx, query, limit)
		if err != nil {
			return toolError(fmt.Sprintf("Error al buscar hechos: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"count":   len(facts),
			"facts":   facts,
		}), nil
	})
}

func (s *Server) registerMemoryConsolidate() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_consolidate",
		Description: "Consolida un episodio de la memoria caliente en la memoria templada.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		episodeID := getInt(args, "episode_id", 0)
		if episodeID == 0 {
			return toolError("episode_id requerido"), nil
		}

		episode, err := s.db.GetEpisode(ctx, int64(episodeID))
		if err != nil {
			return toolError(fmt.Sprintf("Error al obtener episodio: %v", err)), nil
		}
		if episode == nil {
			return toolError("Episodio no encontrado"), nil
		}

		fact := &db.Fact{
			AgentID:     episode.AgentID,
			UserID:      episode.UserID,
			Project:     episode.Project,
			Title:       episode.Title,
			Type:        db.FactType(episode.Type),
			Content:     episode.Content,
			TopicKey:    episode.TopicKey,
			Importance:  episode.Importance,
			Confidence:  0.7,
			PrivacyTier: episode.PrivacyTier,
			Tags:        getStringSliceJoined(req.Arguments, "tags"),
		}

		opts := db.UpsertFactOptions{
			AgentID:  episode.AgentID,
			UserID:   episode.UserID,
			Project:  episode.Project,
			TopicKey: episode.TopicKey,
		}

		if err := s.db.UpsertFact(ctx, opts, fact); err != nil {
			return toolError(fmt.Sprintf("Error al consolidar episodio: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success":   true,
			"fact_id":   fact.ID,
			"message":   fmt.Sprintf("Episodio %d consolidado como hecho %d", episodeID, fact.ID),
		}), nil
	})
}

func (s *Server) registerMemoryDefineIdentity() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_define_identity",
		Description: "Define o actualiza la identidad del agente para un usuario específico.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		identity := &db.Identity{
			AgentID:     getString(args, "agent_id"),
			UserID:      getString(args, "user_id"),
			Name:        getString(args, "name"),
			Traits:      getString(args, "traits"),
			Skills:      getString(args, "skills"),
			Preferences: getString(args, "preferences"),
			Summary:     getString(args, "summary"),
			Personality: getString(args, "personality"),
		}

		if err := s.db.UpdateIdentity(ctx, identity); err != nil {
			return toolError(fmt.Sprintf("Error al actualizar identidad: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"message": "Identidad actualizada",
		}), nil
	})
}

func (s *Server) registerMemoryGetIdentity() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_get_identity",
		Description: "Obtiene la identidad del agente para un usuario específico.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		identity, err := s.db.GetIdentity(ctx, getString(args, "agent_id"), getString(args, "user_id"))
		if err != nil {
			return toolError(fmt.Sprintf("Error al obtener identidad: %v", err)), nil
		}

		if identity == nil {
			return toolResult(map[string]any{
				"success":  false,
				"message":  "Identidad no encontrada",
				"identity": nil,
			}), nil
		}

		return toolResult(map[string]any{
			"success":  true,
			"identity": identity,
		}), nil
	})
}

func (s *Server) registerMemoryUpdateProfile() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_update_profile",
		Description: "Actualiza el perfil del usuario.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		profile := &db.UserProfile{
			UserID:        getString(args, "user_id"),
			Name:          getString(args, "name"),
			Nickname:      getString(args, "nickname"),
			Language:      getString(args, "language"),
			Timezone:      getString(args, "timezone"),
			City:          getString(args, "city"),
			Country:       getString(args, "country"),
			Occupation:    getString(args, "occupation"),
			Company:       getString(args, "company"),
			Preferences:   getString(args, "preferences"),
			Values:        getString(args, "values"),
			HealthNotes:   getString(args, "health_notes"),
			Routine:       getString(args, "routine"),
			Relationships: getString(args, "relationships"),
			Goals:         getString(args, "goals"),
			Summary:       getString(args, "summary"),
		}

		if err := s.db.UpdateUserProfile(ctx, profile); err != nil {
			return toolError(fmt.Sprintf("Error al actualizar perfil: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"message": "Perfil actualizado",
		}), nil
	})
}

func (s *Server) registerMemoryGetProfile() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_get_profile",
		Description: "Obtiene el perfil del usuario.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		profile, err := s.db.GetUserProfile(ctx, getString(args, "user_id"))
		if err != nil {
			return toolError(fmt.Sprintf("Error al obtener perfil: %v", err)), nil
		}

		if profile == nil {
			return toolResult(map[string]any{
				"success": false,
				"message": "Perfil no encontrado",
				"profile": nil,
			}), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"profile": profile,
		}), nil
	})
}

func (s *Server) registerMemoryRememberCore() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_remember_core",
		Description: "Crea un recuerdo central en la memoria de largo plazo (capa fría). Estos recuerdos son permanentes y de alta importancia.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		memory := &db.CoreMemory{
			AgentID:    getString(args, "agent_id"),
			UserID:     getString(args, "user_id"),
			Title:      getString(args, "title"),
			Content:    getString(args, "content"),
			TopicKey:   getString(args, "topic_key"),
			Importance: getInt(args, "importance", 8),
			Source:     getString(args, "source"),
			Emotion:    getString(args, "emotion"),
		}

		if err := s.db.CreateCoreMemory(ctx, memory); err != nil {
			return toolError(fmt.Sprintf("Error al crear recuerdo central: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"id":      memory.ID,
			"message": fmt.Sprintf("Recuerdo central creado con ID %d", memory.ID),
		}), nil
	})
}

func (s *Server) registerMemoryRecallCore() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_recall_core",
		Description: "Obtiene los recuerdos centrales del usuario.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		memories, err := s.db.GetCoreMemories(ctx, getString(args, "agent_id"), getString(args, "user_id"), getInt(args, "limit", 20))
		if err != nil {
			return toolError(fmt.Sprintf("Error al obtener recuerdos centrales: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success":  true,
			"count":    len(memories),
			"memories": memories,
		}), nil
	})
}

func (s *Server) registerMemoryShare() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_share",
		Description: "Comparte un hecho entre múltiples agentes.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		fact := &db.SharedFact{
			AgentID:    getString(args, "agent_id"),
			UserID:     getString(args, "user_id"),
			Project:    getString(args, "project"),
			Title:      getString(args, "title"),
			Type:       getString(args, "type"),
			Content:    getString(args, "content"),
			TopicKey:   getString(args, "topic_key"),
			Visibility: getStringDefault(args, "visibility", "public"),
		}

		if err := s.db.CreateSharedFact(ctx, fact); err != nil {
			return toolError(fmt.Sprintf("Error al compartir hecho: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"id":      fact.ID,
			"message": fmt.Sprintf("Hecho compartido con ID %d", fact.ID),
		}), nil
	})
}

func (s *Server) registerMemorySearch() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_search",
		Description: "Búsqueda híbrida (FTS + vectorial) en todas las capas de memoria.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		opts := db.SearchOptions{
			Query:       getString(args, "query"),
			Mode:        db.SearchMode(getStringDefault(args, "mode", "hybrid")),
			AgentID:     getString(args, "agent_id"),
			UserID:      getString(args, "user_id"),
			Layer:       getString(args, "layer"),
			PrivacyTier: db.PrivacyTier(getString(args, "privacy_tier")),
			Limit:       getInt(args, "limit", 10),
			Alpha:       getFloat(args, "alpha", 0.4),
		}

		result, err := s.db.Search(ctx, opts)
		if err != nil {
			return toolError(fmt.Sprintf("Error en búsqueda: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"count":   len(result.Results),
			"results": result.Results,
			"score":   result.Score,
		}), nil
	})
}

func (s *Server) registerMemoryPrune() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_prune",
		Description: "Elimina episodios expirados de la capa caliente.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		count, err := s.db.PruneExpiredEpisodes(ctx)
		if err != nil {
			return toolError(fmt.Sprintf("Error al purgar episodios: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success":       true,
			"deleted_count": count,
			"message":       fmt.Sprintf("%d episodios expirados eliminados", count),
		}), nil
	})
}

func (s *Server) registerMemoryStats() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_stats",
		Description: "Obtiene estadísticas de uso de memoria.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		stats, err := s.db.GetStats(ctx, getString(args, "agent_id"), getString(args, "user_id"))
		if err != nil {
			return toolError(fmt.Sprintf("Error al obtener estadísticas: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"stats":   stats,
		}), nil
	})
}

func (s *Server) registerMemoryExport() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_export",
		Description: "Exporta memorias a formato JSON.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		export, err := s.db.Export(ctx, getString(args, "agent_id"), getString(args, "user_id"), getStringDefault(args, "layer", "all"))
		if err != nil {
			return toolError(fmt.Sprintf("Error al exportar: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success": true,
			"export":  export,
		}), nil
	})
}

func (s *Server) registerMemoryImport() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_import",
		Description: "Importa memorias desde formato JSON.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		args := req.Arguments
		data := getString(args, "data")
		merge := getBool(args, "merge")

		count, err := s.db.Import(ctx, data, merge)
		if err != nil {
			return toolError(fmt.Sprintf("Error al importar: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success":  true,
			"imported": count,
			"message":  fmt.Sprintf("%d memorias importadas", count),
		}), nil
	})
}

func toolResult(data map[string]any) *mcp.CallToolResult {
	jsonData, _ := json.Marshal(data)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonData)},
		},
	}
}

func toolError(message string) *mcp.CallToolResult {
	fmt.Fprintf(os.Stderr, "[ERROR] %s\n", message)
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{
			&mcp.TextContent{Text: message},
		},
	}
}

func getString(args map[string]any, key string) string {
	if val, ok := args[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getStringDefault(args map[string]any, key, def string) string {
	if val := getString(args, key); val != "" {
		return val
	}
	return def
}

func getStringSlice(args map[string]any, key string) []string {
	if val, ok := args[key]; ok {
		if arr, ok := val.([]any); ok {
			result := make([]string, 0, len(arr))
			for _, v := range arr {
				if str, ok := v.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
	}
	return []string{}
}

func getStringSliceJoined(args map[string]any, key string) string {
	slice := getStringSlice(args, key)
	if len(slice) == 0 {
		return ""
	}
	// Join with comma separator
	result := ""
	for i, s := range slice {
		if i > 0 {
			result += ","
		}
		result += s
	}
	return result
}

func getInt(args map[string]any, key string, def int) int {
	if val, ok := args[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case float64:
			return int(v)
		case string:
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
	}
	return def
}

func getInt64(args map[string]any, key string) int64 {
	if val, ok := args[key]; ok {
		switch v := val.(type) {
		case int64:
			return v
		case int:
			return int64(v)
		case float64:
			return int64(v)
		case string:
			if i, err := strconv.ParseInt(v, 10, 64); err == nil {
				return i
			}
		}
	}
	return 0
}

func getFloat(args map[string]any, key string, def float64) float64 {
	if val, ok := args[key]; ok {
		switch v := val.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
	}
	return def
}

func getBool(args map[string]any, key string) bool {
	if val, ok := args[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func (s *Server) registerMemorySynthesize() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "memory_synthesize",
		Description: "Ejecuta el pipeline completo de síntesis de memoria: Hot→Warm→Cold. Consolida episodios en hechos semánticos y promueve hechos maduros a memorias centrales permanentes.",
	}, func(ctx context.Context, session *mcp.ServerSession, req *mcp.CallToolParamsFor[map[string]any]) (*mcp.CallToolResultFor[any], error) {
		result, err := synthesizer.Synthesize(ctx, s.db, s.cfg)
		if err != nil {
			return toolError(fmt.Sprintf("Error en síntesis: %v", err)), nil
		}

		return toolResult(map[string]any{
			"success":              true,
			"episodes_scanned":     result.Hot.EpisodesScanned,
			"facts_created":        result.Hot.FactsCreated,
			"facts_updated":        result.Hot.FactsUpdated,
			"facts_scanned":        result.Warm.FactsScanned,
			"core_memories_added":  result.Warm.CoreMemoriesAdded,
			"message": fmt.Sprintf(
				"Síntesis completada: %d episodios → %d hechos nuevos, %d actualizados; %d hechos → %d memorias centrales",
				result.Hot.EpisodesScanned, result.Hot.FactsCreated, result.Hot.FactsUpdated,
				result.Warm.FactsScanned, result.Warm.CoreMemoriesAdded,
			),
		}), nil
	})
}
