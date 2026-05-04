package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dhsustainer/gnostor/mnemos/internal/config"
	"github.com/dhsustainer/gnostor/mnemos/internal/db"
	"github.com/dhsustainer/gnostor/mnemos/internal/embeddings"
	"github.com/dhsustainer/gnostor/mnemos/internal/mcp"
	"github.com/dhsustainer/gnostor/mnemos/internal/synthesizer"
	"github.com/spf13/cobra"
)

var (
	Version = "0.1.0"
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "mnemos",
	Short: "Mnemos - Motor de memoria persistente para Gnostor",
	Long: `Mnemos es el motor de memoria de 3 capas para Gnostor.

Capas de memoria:
  - Hot (episódica): TTL 7 días, conversaciones recientes
  - Warm (semántica): Infinita, facts y patterns
  - Cold (identidad): Permanente, core information

Protocolo: MCP (Model Context Protocol)
Database: SQLite with FTS5 + sqlite-vec`,
	Version: Version,
}

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Iniciar server MCP",
	Long:  `Inicia el servidor MCP que expone las 18 herramientas de memoria.`,
	Run: func(cmd *cobra.Command, args []string) {
		if cfg == nil {
			cfg = config.Default()
		}

		dbPath := filepath.Join(cfg.DataDir, "mnemos.db")
		database, err := db.Open(dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error al abrir base de datos: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		var embedder embeddings.Embedder = embeddings.NewNoOpEmbedder()
		if cfg.Embeddings.Provider != "" && cfg.Embeddings.Provider != "noop" {
			switch cfg.Embeddings.Provider {
			case "api":
				embedder = embeddings.NewAPIEmbedder(cfg.Embeddings.APIURL, cfg.Embeddings.APIKey, cfg.Embeddings.Model)
			case "onnx":
				onnxEmbedder, err := embeddings.NewONNXEmbedder(cfg.Embeddings.ModelPath)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error al crear embedder ONNX: %v\n", err)
					os.Exit(1)
				}
				embedder = onnxEmbedder
			default:
				fmt.Fprintf(os.Stderr, "Proveedor de embeddings desconocido: %s, usando noop\n", cfg.Embeddings.Provider)
			}
		}

		server := mcp.NewServer("mnemos", Version, database, embedder, cfg)
		if err := server.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Error al iniciar servidor MCP: %v\n", err)
			os.Exit(1)
		}
	},
}

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Ejecutar migraciones de DB",
	Run: func(cmd *cobra.Command, args []string) {
		if cfg == nil {
			cfg = config.Default()
		}

		dbPath := filepath.Join(cfg.DataDir, "mnemos.db")
		database, err := db.Open(dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error al abrir base de datos: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		fmt.Fprintf(os.Stderr, "Migraciones ejecutadas exitosamente\n")
	},
}

var consolidateCmd = &cobra.Command{
	Use:   "consolidate",
	Short: "Ejecutar síntesis de memoria (Hot→Warm→Cold)",
	Long:  `Consolida episodios recientes en hechos semánticos y promueve hechos importantes a memoria central.`,
	Run: func(cmd *cobra.Command, args []string) {
		if cfg == nil {
			cfg = config.Default()
		}

		dbPath := filepath.Join(cfg.DataDir, "mnemos.db")
		database, err := db.Open(dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error al abrir base de datos: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		ctx := context.Background()
		result, err := synthesizer.Synthesize(ctx, database, cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error en síntesis: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Síntesis completada:\n")
		fmt.Printf("  Hot→Warm: %d episodios escaneados, %d hechos creados, %d actualizados\n",
			result.Hot.EpisodesScanned, result.Hot.FactsCreated, result.Hot.FactsUpdated)
		fmt.Printf("  Warm→Cold: %d hechos escaneados, %d core memories añadidas\n",
			result.Warm.FactsScanned, result.Warm.CoreMemoriesAdded)
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Mostrar versión",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("mnemos/%s\n", Version)
	},
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(mcpCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(consolidateCmd)
	rootCmd.AddCommand(versionCmd)
}

func initConfig() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error obteniendo directorio home: %v\n", err)
		os.Exit(1)
	}

	cfg, err = config.Load()
	if err != nil {
		cfg = config.Default()
		cfg.DataDir = filepath.Join(home, ".gnostor")
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
