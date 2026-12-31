package me.falix.rubimod.block.charge;

import com.mojang.serialization.MapCodec;
import me.falix.rubimod.block.entity.ModBlockEntities;
import me.falix.rubimod.item.charge.RubyChargeable;
import net.minecraft.core.BlockPos;
import net.minecraft.core.Direction;
import net.minecraft.server.level.ServerLevel;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.util.RandomSource;
import net.minecraft.world.InteractionHand;
import net.minecraft.world.ItemInteractionResult;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.context.BlockPlaceContext;
import net.minecraft.world.level.BlockGetter;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.BaseEntityBlock;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.Mirror;
import net.minecraft.world.level.block.RenderShape;
import net.minecraft.world.level.block.Rotation;
import net.minecraft.world.level.block.entity.BlockEntity;
import net.minecraft.world.level.block.entity.BlockEntityTicker;
import net.minecraft.world.level.block.entity.BlockEntityType;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.level.block.state.StateDefinition;
import net.minecraft.world.level.block.state.properties.BlockStateProperties;
import net.minecraft.world.level.block.state.properties.BooleanProperty;
import net.minecraft.world.level.block.state.properties.DirectionProperty;
import net.minecraft.world.level.block.state.properties.IntegerProperty;
import net.minecraft.world.phys.BlockHitResult;
import org.jetbrains.annotations.Nullable;

/**
 * Stores Ruby charge (movement) and spends it on release.
 *
 * <p>Faces:
 * <ul>
 *   <li><b>Front</b> ({@link #FACING}): a rising redstone edge here releases the cell.</li>
 *   <li><b>Four sides</b>: a redstone signal of strength N makes the cell release
 *       itself automatically every N seconds.</li>
 *   <li><b>Back</b>: emits a short redstone pulse each time the cell releases.</li>
 * </ul>
 * Right-clicking with a Ruby tool moves charge into the tool.
 * Charge logic lives in {@link RubyCellBlockEntity}.
 */
public class RubyCellBlock extends BaseEntityBlock {

    public static final MapCodec<RubyCellBlock> CODEC = simpleCodec(RubyCellBlock::new);
    /** The release input face. The pulse comes out of the opposite face. */
    public static final DirectionProperty FACING = BlockStateProperties.FACING;
    /** Visual charge stage: 0 = empty, 1-4 = quarter steps up to full. */
    public static final IntegerProperty CHARGE = IntegerProperty.create("charge", 0, 4);
    /** Remembers the front input so only a rising edge triggers a release. */
    public static final BooleanProperty POWERED = BlockStateProperties.POWERED;
    /** True while the back face is emitting its release pulse. */
    public static final BooleanProperty PULSING = BooleanProperty.create("pulsing");

    /** Length of the release pulse in game ticks (2 redstone ticks). */
    public static final int PULSE_TICKS = 4;

    public RubyCellBlock(Properties properties) {
        super(properties);
        registerDefaultState(stateDefinition.any()
                .setValue(FACING, Direction.NORTH)
                .setValue(CHARGE, 0)
                .setValue(POWERED, false)
                .setValue(PULSING, false));
    }

    @Override
    protected MapCodec<? extends BaseEntityBlock> codec() {
        return CODEC;
    }

    @Override
    protected void createBlockStateDefinition(StateDefinition.Builder<Block, BlockState> builder) {
        builder.add(FACING, CHARGE, POWERED, PULSING);
    }

    /** The front (input) faces the player who placed it, like an observer's face. */
    @Override
    public BlockState getStateForPlacement(BlockPlaceContext context) {
        return defaultBlockState().setValue(FACING, context.getNearestLookingDirection().getOpposite());
    }

    @Override
    protected BlockState rotate(BlockState state, Rotation rotation) {
        return state.setValue(FACING, rotation.rotate(state.getValue(FACING)));
    }

    @Override
    protected BlockState mirror(BlockState state, Mirror mirror) {
        return state.rotate(mirror.getRotation(state.getValue(FACING)));
    }

    @Override
    protected RenderShape getRenderShape(BlockState state) {
        return RenderShape.MODEL;
    }

    // ---- Comparator: stored charge ----

    @Override
    protected boolean hasAnalogOutputSignal(BlockState state) {
        return true;
    }

    @Override
    protected int getAnalogOutputSignal(BlockState state, Level level, BlockPos pos) {
        return level.getBlockEntity(pos) instanceof RubyCellBlockEntity cell ? cell.getComparatorOutput() : 0;
    }

    // ---- Redstone output: release pulse from the back face only ----

    @Override
    protected boolean isSignalSource(BlockState state) {
        return true;
    }

    @Override
    protected int getSignal(BlockState state, BlockGetter level, BlockPos pos, Direction direction) {
        // `direction` points from the asking neighbour towards this block; the back neighbour asks with FACING.
        if (!state.getValue(PULSING) || direction != state.getValue(FACING)) {
            return 0;
        }
        return level.getBlockEntity(pos) instanceof RubyCellBlockEntity cell ? cell.getPulseStrength() : 15;
    }

    @Override
    protected int getDirectSignal(BlockState state, BlockGetter level, BlockPos pos, Direction direction) {
        return getSignal(state, level, pos, direction);
    }

    /** Called by the block entity when it releases: starts the back pulse. */
    void startPulse(Level level, BlockPos pos, BlockState state) {
        if (!state.getValue(PULSING)) {
            level.setBlock(pos, state.setValue(PULSING, true), Block.UPDATE_ALL);
            updateBack(level, pos, state);
        }
        level.scheduleTick(pos, this, PULSE_TICKS);
    }

    @Override
    protected void tick(BlockState state, ServerLevel level, BlockPos pos, RandomSource random) {
        if (state.getValue(PULSING)) {
            level.setBlock(pos, state.setValue(PULSING, false), Block.UPDATE_ALL);
            updateBack(level, pos, state);
        }
    }

    /** Broken mid-pulse: whatever the back face was powering must notice that the signal is gone. */
    @Override
    protected void onRemove(BlockState state, Level level, BlockPos pos, BlockState newState, boolean movedByPiston) {
        if (!level.isClientSide && !state.is(newState.getBlock()) && state.getValue(PULSING)) {
            updateBack(level, pos, state);
        }
        super.onRemove(state, level, pos, newState, movedByPiston);
    }

    private void updateBack(Level level, BlockPos pos, BlockState state) {
        Direction facing = state.getValue(FACING);
        BlockPos back = pos.relative(facing.getOpposite());
        level.neighborChanged(back, this, pos);
        level.updateNeighborsAtExceptFromFacing(back, this, facing);
    }

    // ---- Redstone input: front = release, sides = timer ----

    /** Signal entering the front face. */
    static int frontInput(Level level, BlockPos pos, BlockState state) {
        Direction facing = state.getValue(FACING);
        return level.getSignal(pos.relative(facing), facing);
    }

    /** Strongest signal entering any of the four side faces (not front, not back). */
    static int sideInput(Level level, BlockPos pos, BlockState state) {
        Direction.Axis axis = state.getValue(FACING).getAxis();
        int best = 0;
        for (Direction direction : Direction.values()) {
            if (direction.getAxis() != axis) {
                best = Math.max(best, level.getSignal(pos.relative(direction), direction));
            }
        }
        return best;
    }

    @Override
    protected void neighborChanged(BlockState state, Level level, BlockPos pos, Block neighborBlock,
                                   BlockPos neighborPos, boolean movedByPiston) {
        if (level.isClientSide) {
            return;
        }
        boolean powered = frontInput(level, pos, state) > 0;
        if (powered == state.getValue(POWERED)) {
            return;
        }
        level.setBlock(pos, state.setValue(POWERED, powered), Block.UPDATE_CLIENTS);
        if (powered && level.getBlockEntity(pos) instanceof RubyCellBlockEntity cell) {
            cell.release();
        }
    }

    // ---- Right-click with a Ruby tool: recharge it ----

    @Override
    protected ItemInteractionResult useItemOn(ItemStack stack, BlockState state, Level level, BlockPos pos,
                                              Player player, InteractionHand hand, BlockHitResult hitResult) {
        if (!(stack.getItem() instanceof RubyChargeable)) {
            return ItemInteractionResult.PASS_TO_DEFAULT_BLOCK_INTERACTION;
        }
        if (player instanceof ServerPlayer serverPlayer && level.getBlockEntity(pos) instanceof RubyCellBlockEntity cell) {
            cell.rechargeTool(serverPlayer, stack);
        }
        return ItemInteractionResult.sidedSuccess(level.isClientSide);
    }

    @Override
    public BlockEntity newBlockEntity(BlockPos pos, BlockState state) {
        return new RubyCellBlockEntity(pos, state);
    }

    @Nullable
    @Override
    public <T extends BlockEntity> BlockEntityTicker<T> getTicker(Level level, BlockState state, BlockEntityType<T> type) {
        if (level.isClientSide) {
            return null;
        }
        return createTickerHelper(type, ModBlockEntities.RUBY_CELL, RubyCellBlockEntity::serverTick);
    }
}
