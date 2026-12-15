package handler

import (
	log "github.com/BayCEER/bayeos/bayeos-api/logger"
	m "github.com/BayCEER/bayeos/bayeos-api/middleware"
	mo "github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/BayCEER/bayeos/bayeos-api/service"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmoiron/sqlx"
	"go.opentelemetry.io/otel/trace"
)

type Handler struct {
	UserService       service.UserService
	NodeService       service.NodeService
	NodeTokenService  service.NodeTokenService
	NodePrivService   service.NodePrivService
	IDTokenService    service.IDTokenService
	UserGroupService  service.UserGroupService
	ImageService      service.ImageService
	ChartService      service.ChartService
	FavoriteService   service.FavoriteService
	TimeseriesService service.TimeseriesService
	NodeAccessFactory service.NodeAccessFactory
}

type Config struct {
	AssetsPath string
	Router     *gin.Engine
	// BasePath is the URL prefix (context) under which every handler is
	// registered, e.g. "bayeos-api". Routes drop the legacy "/api" segment and
	// are mounted as /<BasePath>/<route>.
	BasePath          string
	UserService       service.UserService
	NodeService       service.NodeService
	NodeTokenService  service.NodeTokenService
	NodePrivService   service.NodePrivService
	IDTokenService    service.IDTokenService
	UserGroupService  service.UserGroupService
	ImageService      service.ImageService
	ChartService      service.ChartService
	FavoriteService   service.FavoriteService
	TimeseriesService service.TimeseriesService
	NodeAccessFactory service.NodeAccessFactory

	Tracer trace.Tracer

	// SqlDB is the PostgreSQL connection handed to plugins via plugin.Host.
	SqlDB *sqlx.DB

	// Quest is the QuestDB connection pool handed to plugins.
	Quest *pgxpool.Pool
}

func NewMainHandler(c *Config) {
	h := &Handler{
		UserService:       c.UserService,
		NodeService:       c.NodeService,
		NodeTokenService:  c.NodeTokenService,
		NodePrivService:   c.NodePrivService,
		IDTokenService:    c.IDTokenService,
		UserGroupService:  c.UserGroupService,
		ImageService:      c.ImageService,
		ChartService:      c.ChartService,
		FavoriteService:   c.FavoriteService,
		TimeseriesService: c.TimeseriesService,
		NodeAccessFactory: c.NodeAccessFactory,
	}

	r := c.Router
	base := "/" + c.BasePath

	// errors raised via mw.Abort/c.Error must be converted into the ErrorResponse body before any route handlers run.
	r.Use(m.Middleware())

	log.Debugf("serving static assets from:%v on %v/assets", c.AssetsPath, base)
	r.Use(static.Serve(base+"/assets", static.LocalFile(c.AssetsPath, false)))

	// Public
	r.POST(base+"/auth/signin", h.SignIn)
	r.POST(base+"/auth/signup", h.SignUp)

	// Secured by AuthUser middleware, which validates the ID token and adds the user to the context.
	sec := r.Group(base).Use(m.AuthUser(c.IDTokenService, c.NodeAccessFactory), m.TraceUser())
	// nodeSec additionally accepts a Node-Token header in place of the Bearer
	// token, so node and timeseries routes can be used by both users and tokens.
	nodeSec := r.Group(base).Use(m.AuthUserOrNodeToken(c.IDTokenService, c.NodeTokenService, c.NodeAccessFactory), m.TraceUser())
	sec.PUT("/auth/refresh", h.RefreshIDToken)
	sec.PUT("/auth/password", h.SetPassword)
	sec.POST("/auth/signout", h.SignOut)

	// Images are readable by any authenticated user. Upload and delete remain
	// restricted to the owning user or a superuser.
	sec.GET("/images", h.GetAllImages)

	// Users
	sec.GET("/users", h.GetUsers)
	sec.GET("/users/:id", m.IdFromPath("id", "UserID"), m.UserPermissionCheck(), h.GetUser)

	sec.GET("/users/:id/image", m.IdFromPath("id", "UserID"), h.GetUserImage)

	sec.POST("/users/:id/image", m.IdFromPath("id", "UserID"), m.UserPermissionCheck(), h.CreateUserImage)
	sec.DELETE("/users/:id/image", m.IdFromPath("id", "UserID"), m.UserPermissionCheck(), h.DeleteUserImage)

	sec.GET("/users/:id/privileges", m.IdFromPath("id", "UserID"), m.UserPermissionCheck(), h.GetUserPrivileges)
	sec.GET("/users/:id/privileges/view", m.IdFromPath("id", "UserID"), m.UserPermissionCheck(), h.GetUserPrivilegesView)

	sec.POST("/users", m.AuthSuper(), h.CreateUser)

	sec.PATCH("/users/:id", m.IdFromPath("id", "UserID"), m.UserPermissionCheck(), h.UpdateUser)
	sec.DELETE("/users/:id", m.AuthSuper(), h.DeleteUser)

	// User group
	groupReadCheck := m.GroupMemberAccessCheck(c.UserGroupService, false)
	groupAdminCheck := m.GroupMemberAccessCheck(c.UserGroupService, true)

	sec.GET("/usergroups", h.GetUserGroups)
	sec.POST("/usergroups", m.AuthSuper(), h.CreateUserGroup)

	sec.GET("/usergroups/:id", m.IdFromPath("id", "GroupID"), groupReadCheck, h.GetUserGroup)
	sec.GET("/usergroups/:id/image", m.IdFromPath("id", "GroupID"), h.GetUserGroupImage)
	sec.PATCH("/usergroups/:id", m.IdFromPath("id", "GroupID"), m.AuthSuper(), h.UpdateUserGroup)
	sec.DELETE("/usergroups/:id", m.IdFromPath("id", "GroupID"), m.AuthSuper(), h.DeleteUserGroup)

	sec.GET("/usergroups/:id/members", m.IdFromPath("id", "GroupID"), groupReadCheck, h.GetUserGroupMembers)
	sec.POST("/usergroups/:id/members", m.IdFromPath("id", "GroupID"), groupAdminCheck, h.AddUserGroupMembers)
	sec.PATCH("/usergroups/:id/members/:uid", m.IdFromPath("id", "GroupID"), m.IdFromPath("uid", "UserID"), groupAdminCheck, h.UpdateUserGroupMemberRole)
	sec.DELETE("/usergroups/:id/members/:uid", m.IdFromPath("id", "GroupID"), m.IdFromPath("uid", "UserID"), groupAdminCheck, h.RemoveUserGroupMember)

	sec.GET("/usergroups/:id/privileges", m.AuthSuper(), h.GetUserGroupPrivileges)

	// Node (users and node tokens)
	nodeSec.GET("/nodes/search", h.SearchNodesByAntPath)
	nodeSec.GET("/nodes", h.GetNodes)

	rwCheck := m.NodePermissionCheck(mo.READ_PERMISSION + mo.WRITE_PERMISSION)
	rwgCheck := m.NodePermissionCheck(mo.FULL_PERMISSION)

	nodeSec.POST("/nodes", m.ResolvePathOrIdFromBody("parent_id", "node_path", "NodeID"), rwCheck, h.CreateNode)
	nodeSec.GET("/nodes/:id/children", m.IdFromPath("id", "NodeID"), rwCheck, h.GetNodeChildren)
	nodeSec.GET("/nodes/:id/parents", m.IdFromPath("id", "NodeID"), rwCheck, h.GetNodeParents)
	nodeSec.GET("/nodes/:id", m.IdFromPath("id", "NodeID"), rwCheck, h.GetNode)
	nodeSec.PATCH("/nodes/:id", m.IdFromPath("id", "NodeID"), rwCheck, h.UpdateNode)
	nodeSec.DELETE("/nodes/:id", m.IdFromPath("id", "NodeID"), rwCheck, h.DeleteNode)

	// Token and privilege management stay user-only: a node token must not be
	// able to mint tokens or hand out privileges. Managing tokens requires full
	// node permission because tokens expose credentials and are not revalidated
	// against the creator's current user or group permissions.
	sec.GET("/nodes/:id/tokens", m.IdFromPath("id", "NodeID"), rwgCheck, h.GetNodeTokens)
	sec.POST("/nodes/:id/tokens", m.IdFromPath("id", "NodeID"), rwgCheck, h.CreateNodeToken)
	sec.GET("/nodes/:id/tokens/:nid", m.IdFromPath("id", "NodeID"), rwgCheck, h.GetNodeToken)
	sec.DELETE("/nodes/:id/tokens/:nid", m.IdFromPath("id", "NodeID"), rwgCheck, h.DeleteNodeToken)
	sec.PATCH("/nodes/:id/tokens/:nid", m.IdFromPath("id", "NodeID"), rwgCheck, h.UpdateNodeToken)
	sec.GET("/nodes/:id/privileges", m.IdFromPath("id", "NodeID"), rwCheck, h.GetNodePrivs)
	sec.POST("/nodes/:id/privileges", m.IdFromPath("id", "NodeID"), rwgCheck, h.CreateNodePriv)
	sec.GET("/nodes/:id/privileges/:pid", m.IdFromPath("id", "NodeID"), rwCheck, h.GetNodePriv)
	sec.PATCH("/nodes/:id/privileges/:pid", m.IdFromPath("id", "NodeID"), rwgCheck, h.UpdateNodePriv)
	sec.DELETE("/nodes/:id/privileges/:pid", m.IdFromPath("id", "NodeID"), rwgCheck, h.DeleteNodePrivilege)

	// Timeseries (users and node tokens)
	nodeSec.POST("/timeseries", m.ResolvePathOrIdFromBody("parent_id", "node_path", "NodeID"), rwCheck, h.CreateTimeseries)
	nodeSec.GET("/timeseries/data", h.QueryTimeseriesDataBatch)
	nodeSec.POST("/timeseries/data", h.AddTimeseriesDataBatch)
	nodeSec.GET("/timeseries/:id", m.IdFromPath("id", "NodeID"), rwCheck, h.GetTimeseries)
	nodeSec.PATCH("/timeseries/:id", m.IdFromPath("id", "NodeID"), rwCheck, h.UpdateTimeseries)
	nodeSec.DELETE("/timeseries/:id", m.IdFromPath("id", "NodeID"), rwCheck, h.DeleteTimeseries)
	nodeSec.POST("/timeseries/:id/data", m.IdFromPath("id", "NodeID"), rwCheck, h.AddTimeseriesData)
	nodeSec.GET("/timeseries/:id/data", m.IdFromPath("id", "NodeID"), rwCheck, h.QueryTimeseriesData)
	nodeSec.GET("/timeseries/:id/count", m.IdFromPath("id", "NodeID"), rwCheck, h.QueryTimeseriesCount)

	// Chart
	sec.GET("/charts", h.GetCharts)
	sec.POST("/charts", h.CreateChart)
	sec.GET("/charts/:id", h.GetChart)
	sec.PATCH("/charts/:id", h.UpdateChart)
	sec.DELETE("/charts/:id", h.DeleteChart)

	// Favorite
	sec.GET("/favorites", h.GetFavorites)
	sec.POST("/favorites", h.CreateFavorite)
	sec.DELETE("/favorites/:id", h.DeleteFavorite)

}
