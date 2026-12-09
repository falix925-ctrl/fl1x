package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import me.falix.rubimod.item.charge.RubyChargeable;
import net.minecraft.core.BlockPos;
import net.minecraft.network.chat.Component;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.tags.BlockTags;
import net.minecraft.world.entity.LivingEntity;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.ShovelItem;
import net.minecraft.world.item.Tier;
import net.minecraft.world.item.TooltipFlag;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.state.BlockState;

import java.util.List;

/**
 * Charged ability (automatic): digs a 3x3 area facing the player's look
 * direction. Only shovel-mineable blocks around the broken one are dug.
 */
public class RubyShovelItem extends ShovelItem implements RubyChargeable, RubyBreakAbility {

    public RubyShovelItem(Tier tier, Properties properties) {
        super(tier, properties);
    }

    @Override
    public void onBlockBroken(ItemStack stack, ServerPlayer player, Level level, BlockPos pos, BlockState state) {
        if (state.is(BlockTags.MINEABLE_WITH_SHOVEL)
                && RubyCharge.get(stack, level) >= RubyAbilities.AREA_COST_PER_BLOCK) {
            List<BlockPos> area = RubyAbilities.planeAround(pos, player).stream()
                    .filter(p -> {
                        BlockState s = level.getBlockState(p);
                        return s.is(BlockTags.MINEABLE_WITH_SHOVEL) && s.getDestroySpeed(level, p) >= 0;
                    })
                    .toList();
            RubyAbilities.breakBlocks(player, stack, area, RubyAbilities.AREA_COST_PER_BLOCK);
        }
    }

    @Override
    public void appendHoverText(ItemStack stack, TooltipContext context, List<Component> tooltip, TooltipFlag flag) {
        super.appendHoverText(stack, context, tooltip, flag);
        RubyCharge.appendTooltip(stack, tooltip);
    }
}
